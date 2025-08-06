package main

import (
	"context"
	"fmt"
	"net/http"

	pb "example.com/my/package/helloworld/example.com/my/package/helloworld"
)

func main() {
	client := pb.NewHelloWorldProtobufClient("http://localhost:8080", &http.Client{})

	resp, err := client.Hello(context.Background(), &pb.HelloReq{Subject: "World2"})
	if err == nil {
		fmt.Println(resp.Text) // prints "Hello World"
	}

	httpClient := pb.NewHelloWorldJSONClient("http://localhost:8080", &http.Client{})

	resp2, err := httpClient.Hello(context.Background(), &pb.HelloReq{Subject: "World3 via HTTP"})
	if err == nil {
		fmt.Println(resp2.Text)
	}

	// You can't directly call the Twirp endpoint from a browser unless you manually craft the HTTP request.
	// Twirp JSON endpoints accept POST requests with a JSON body.
	// Example using curl (can be adapted for browser tools like Postman or fetch API):

	// curl -X POST \
	//   -H "Content-Type: application/json" \
	//   -d '{"subject":"World from curl"}' \
	//   http://localhost:8080/twirp/example.com.my.package.helloworld.HelloWorld/Hello

	// In a browser, you can use fetch like:
	// fetch('http://localhost:8080/twirp/example.com.my.package.helloworld.HelloWorld/Hello', {
	//   method: 'POST',
	//   headers: { 'Content-Type': 'application/json' },
	//   body: JSON.stringify({ subject: 'World from browser' })
	// }).then(r => r.json()).then(console.log);

	// Note: CORS must be enabled on the server for browser requests to work.
}
