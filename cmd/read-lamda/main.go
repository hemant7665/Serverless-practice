package main

import (
	"lamdaPractice/internal/read"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	lambda.Start(read.Handler)
}
