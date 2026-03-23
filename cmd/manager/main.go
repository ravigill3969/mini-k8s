package main

import (
	"flag"
	"fmt"
	"mini-k8s/cmds/delete"
	"mini-k8s/cmds/list"
	"mini-k8s/compile"
	"mini-k8s/network/proxyserver"
	"mini-k8s/network/servers"
	"mini-k8s/parser"
	"mini-k8s/storage"
	"mini-k8s/storage/model"
	"mini-k8s/validate"

	"time"
)

type Flag struct {
	desired_count int
	name          string
	portMin       int
	portMax       int
}

func NewFlag(count int, name string, pMin, pMax int) *Flag {
	if count <= 0 {
		count = 1
	}

	return &Flag{
		desired_count: count,
		name:          name,
		portMin:       pMin,
		portMax:       pMax,
	}
}

// 30000–32767
func main() {

	// if build we build compile and store the service
	// if run we run the servers, based on user parameters
	build := flag.Bool("build", false, "Building the service")
	name := flag.String("s_name", "my_service_1", "Name for the service")
	dirPath := flag.String("s_path", "is_required", "Path to the dir")

	run := flag.Bool("run", false, "Run the servers")
	minPort := flag.Int("minport", 30000, "Min port; default:30000")
	maxPort := flag.Int("maxport", 32767, "Max port; default: 32767")
	mainPort := flag.Int("mainport", 80, "Main port for proxy server")
	auto := flag.Bool("auto", false, "Machine will go to 0 servers on no traffic and go as high as 10")
	minServices := flag.Int("min_services", 1, "Servers running will be {minservices} if there is no traffic")
	maxServices := flag.Int("max_services", 1, "Servers running will be {maxservices} if there is high traffic")

	ContainerId := flag.String("cid", "is_required", "Container Id")

	//list cmd -list=table or -list
	listFlag := flag.String("list", "empty", "Print the list of all binaries stored")

	//delete cmd -delete=all -delete={id}
	deleteFlag := flag.String("delete", "empty", "Delete container according to provided argument")

	flag.Parse()

	if !*build && !*run && *listFlag == "empty" && *deleteFlag == "empty" {
		fmt.Println("Error: Please specify an action (-build, -run, -list, or -delete)")
		return
	}

	if *run {
		if *ContainerId == "" || *ContainerId == "is_required" {
			fmt.Println("Error: Container ID (-cid) is required")
			return
		}

		if *maxPort-*minPort <= 10 {
			fmt.Println("For auto atleast 10 ports are required.")
			return
		}

		minServers := *minServices
		maxServers := *maxServices

		if *auto {
			minServers = 1
			maxServers = 10
		}
		err := validate.ValidateConfig(*minPort, *maxPort, minServers, maxServers)

		if err != nil {
			fmt.Println(err)
			return
		}

		sharedModel := proxyserver.NewProxyMain(minServers, *minPort, *maxPort, *mainPort, *ContainerId, minServers, maxServers)

		metrics := proxyserver.NewTrafficMetrices()

		mgr := servers.NewManager(sharedModel, metrics)
		go mgr.StartServers()

		controller := proxyserver.ProxyController{ProxyMain: sharedModel}
		controller.StartMainServer(metrics)
	}

	if *dirPath == "is_required" {
		fmt.Println("dirPath is required")
		return
	}

	if *listFlag != "empty" {
		list.ListMain(*listFlag)
		return
	}

	if *deleteFlag != "empty" {
		delete.DeleteCmd(*deleteFlag)
		return
	}

	// min, max, err := parser.ParsingPortRange(*portRange)

	// var portRangeInt []int

	// portRangeInt = append(portRangeInt, min, max)

	// if err != nil {
	// 	fmt.Println("Please input a valid numbers for port range")
	// 	return
	// }

	path, err := compile.Compile(*dirPath)

	if err != nil {
		fmt.Println("Error::Compile error :: ", err)
		return
	}

	path, id, err := storage.MoveToVault(path)

	if err != nil {
		fmt.Println("Error:Moving file to bin :: ", err)
		return
	}

	err = storage.RecordInJson(model.ServiceEntry{
		ID:         id,
		Name:       *name,
		BinaryPath: path,
		CreatedAt:  time.Now(),
	})

	if err != nil {
		fmt.Println("Error:Adding entry to json file after storing .bin file to /bin :: ", err)
		return
	}

	// data is in waw format in hexa
	rawData, err := storage.LoadAllJSONEntries()

	//convert to string
	stringData := (parser.BytesToString(rawData))

	fmt.Println(stringData)

	// convert it to json
	// t, err := parser.ConvertToJSON[model.Registry](string(rawData))

	// fmt.Println(t, err)

}
