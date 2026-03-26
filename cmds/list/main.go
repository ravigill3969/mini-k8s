package list

import (
	"fmt"
	"mini-k8s/error"
	"mini-k8s/parser"
	"mini-k8s/storage"
	"mini-k8s/storage/model"

	"os"
	"text/tabwriter"
)

func ListMain(cmd string) {
	rawData, err := storage.LoadAllJSONEntries()

	if err != nil {
		error.ListError("while reading json file from list", err)
		return
	}

	if cmd == "n" {
		normalPrintOut(rawData)
		return
	}

	if cmd == "t" {
		printListTable(rawData)
		return
	}

	if cmd == "help" {
		help()
		return
	}

	if cmd == "" {
		fmt.Println("run -list=help for list of cmds")
		return
	}

	fmt.Println("-list=" + cmd + " " + "doesnot exist")
	fmt.Println("-list=<choose from following options>")
	help()
	return

}

// for list command
func normalPrintOut(rawData []byte) {
	strData := parser.BytesToString(rawData)

	fmt.Println(strData)
}

// for table list command
func printListTable(rawData []byte) {
	strData := parser.BytesToString(rawData)
	jsonData, err := parser.ConvertToJSON[model.Registry](strData)
	if err != nil {
		error.ListError("while converting string to json format", err)
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 1, 1, 3, ' ', tabwriter.Debug)

	fmt.Fprintln(w, "index\t ID\t| NAME\t| LOCATION\t| CREATED")
	fmt.Fprintln(w, "--\t| ----\t| --------\t| -------")

	for i, e := range jsonData.Services {
		fmt.Fprintf(w, "%d\t| %s\t| %s\t| %s\t| %s\n",
			i,
			e.ID,
			e.Name,
			e.BinaryPath[0:57],
			e.CreatedAt,
		)
	}

	w.Flush()

}

func help() {
	fmt.Println("-list is used for reterieving all the containers")
	fmt.Println("run -list=t    ---for table format---")
	fmt.Println("run -list=n    ---for json format---")
	fmt.Println("run -list=help ---for help---")
}
