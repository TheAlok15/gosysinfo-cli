package internals

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func ReadEnv() {

	err := godotenv.Load()

	if err != nil{
		fmt.Print("error is there ", err)
	}

	name := os.Getenv("NAME")
	openApiKey := os.Getenv("OPEN_API_KEY")

fmt.Println("=======Your ENV info======")
	fmt.Println("Name : ", name)
	fmt.Println("OpenApiKey : ", openApiKey)

}