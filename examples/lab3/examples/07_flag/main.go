package main

import (
	"flag"
	"fmt"
	"runtime/debug"
)

var (
	versionFlag    = flag.Bool("version", false, "show version of app")
	configPathFlag = flag.String("config", "configs/config.yaml", "path to config file")

	userName  string
	procCount int64
)

func init() {
	flag.StringVar(&userName, "name", "noroot", "name of user")
	flag.Int64Var(&procCount, "proc", 1, "proc count")

	// flag.Parse()
}

func main() {
	buildInfo, _ := debug.ReadBuildInfo()
	switch {
	case *versionFlag:
		fmt.Println(buildInfo.GoVersion)
	}

	if userName == "root" {
		fmt.Printf("open config from: %s\n", *configPathFlag)
		fmt.Printf("run app on %d proc\n", procCount)
	}
	fmt.Println("Hi,", userName)

}
