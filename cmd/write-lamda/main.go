package main

import (
	"lamdaPractice/internal/write"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	lambda.Start(write.Handler)
}
