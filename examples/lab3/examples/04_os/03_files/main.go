package main

import (
	"fmt"
	"os"
	"path"
)

var (
	dir      = "tmp"
	filename = "04_os_files_example.txt"
)

func main() {
	err := os.Mkdir(dir, 0764)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}

	file, err := os.OpenFile(path.Join(dir, filename), os.O_APPEND|os.O_CREATE|os.O_RDWR, 0777)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}
	defer file.Close()

	if _, err := file.Write([]byte("Lets go programming\n")); err != nil {
		panic(err)
	}

	stats, err := os.Stat(path.Join(dir, filename))
	fmt.Printf("file stats:\n\tname: %s\n\tis_dir: %t\n\tmode: %s\n\tsize: %d bytes\n\tlast_mod: %s\n", stats.Name(), stats.IsDir(), stats.Mode(), stats.Size(), stats.ModTime().String())
	if err != nil {
		panic(err)
	}

	var data = make([]byte, 10)
	if _, err := file.ReadAt(data, 0); err != nil {
		panic(err)
	}
	fmt.Println("data from file:", string(data))
}
