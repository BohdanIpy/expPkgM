package main

import (
	"fmt"
	"log"

	"github.com/BohdanIpy/256_modules/v2/internal/storage"
)

func main() {
	st := storage.NewStorage("")
	file, err := st.Upload("text.txt", []byte("some data"))
	if err != nil {
		log.Fatal("cannot upload file")
	}
	fmt.Println("File uploaded: ", file.String())

	restoredFile, err := st.GetById(file.UUID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("File restored: ", restoredFile.String())
}
