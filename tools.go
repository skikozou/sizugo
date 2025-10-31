package main

import (
	"fmt"
	"os"
	"os/exec"
)

const code = `package main

import "github.com/sirupsen/logrus"

func logrusInit() {
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.TextFormatter{
		ForceColors:            true,
		DisableLevelTruncation: true,
		PadLevelText:           true,
	})
}

func main() {
	logrusInit()
	logrus.Info("%s")
}
`

func GoInit(args []string) error {
	name := args[0]

	file, err := os.Create("main.go")
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(fmt.Sprintf(code, name))
	if err != nil {
		return err
	}

	err = exec.Command("go", "mod", "init", name).Run()
	if err != nil {
		return err
	}

	err = exec.Command("go", "get", "github.com/sirupsen/logrus").Run()
	if err != nil {
		return err
	}

	return nil
}
