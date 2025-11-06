package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	internal "github.com/anthonybliss1/helper/internal/py-libs"
)

func main() {
	fmt.Print(`
    __  __     __
   / / / /__  / /___  ___  _____
  / /_/ / _ \/ / __ \/ _ \/ ___/
 / __  /  __/ / /_/ /  __/ /
/_/ /_/\___/_/ .___/\___/_/
            /_/

`)

	fmt.Println("Welcome to Helper!")

	reader := bufio.NewReader(os.Stdin)
	var inputFilePath string
	var err error
	var validFile = false

	for validFile == false {
		fmt.Print("\nPlease enter the PDF filepath: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		inputFilePath = strings.TrimSpace(input)

		fileExtension := strings.TrimSpace(path.Ext(inputFilePath))

		if err = validateFileType(fileExtension); err != nil {
			fmt.Printf("%v\n\n", err)
		} else {
			validFile = true
		}
	}

	ep, ef, err := internal.NewPDFPython()
	if err != nil {
		log.Panic(err)
	}
	defer ep.Cleanup()
	defer ef.Cleanup()

	pyCode := fmt.Sprintf(`
from pdftext.extraction import plain_text_output
text = plain_text_output(%q)
print(text)
`, inputFilePath)

	cmd, err := ep.PythonCmd("-c", pyCode)

	if err != nil {
		log.Panic(err)
	}

	fmt.Println("\n<Your Document Starts Here>")
	fmt.Println("~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~")

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		log.Panic(err)
	}
}

func validateFileType(fileExtension string) error {
	if fileExtension != ".pdf" {
		return errors.New("[ERROR] Please share the path of a PDF file")
	}
	return nil
}
