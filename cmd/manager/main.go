package main

import (
	"flag"
	"fmt"
	"mini-k8s/cmds/delete"
	"mini-k8s/cmds/list"
	"mini-k8s/compile"
	proxy "mini-k8s/network/main"
	"mini-k8s/network/servers"
	"mini-k8s/parser"
	"mini-k8s/storage"
	"mini-k8s/storage/model"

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
	servicCount := flag.Int("s_count", 1, "Number of instances for this service to run")

	// if build we build compile and store the service
	// if run we run the servers, based on user parameters
	build := flag.Bool("build", false, "Building the service")
	name := flag.String("s_name", "my_service_1", "Name for the service")
	dirPath := flag.String("s_path", "is_required", "Path to the dir")

	run := flag.Bool("run", false, "Run the servers")
	minPort := flag.Int("minport", 30000, "Min port")
	maxPort := flag.Int("maxport", 32767, "Max port")
	mainPort := flag.Int("mainport", 80, "Main port for proxy server")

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
		if *ContainerId == "is_required" {
			fmt.Println("Error: Container ID (-cid) is required to run")
			return
		}

		// initialize the model
		sharedModel := proxy.NewProxyMain(*servicCount, *minPort, *maxPort, *mainPort, *ContainerId)

		controller := proxy.ProxyController{
			ProxyMain: sharedModel,
		}

		fmt.Printf("Starting %d instances of %s...\n", *servicCount, *ContainerId)

		proxServers := servers.NewManager(sharedModel)
		go proxServers.StartServers()
		// start the servers AND the proxy
		// (Note: You might want to run StartServers() before ProxyServerMain)
		controller.ProxyServerMain()
		return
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
