package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	protobuff "github.com/cloudfoundry/cf-acceptance-tests/helpers/assets/test"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	appURI := "grpc.shamrockgreen.cf-app.com:443"

	tlsConfig := tls.Config{InsecureSkipVerify: true}
	creds := credentials.NewTLS(&tlsConfig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(
		ctx,
		appURI,
		grpc.WithTransportCredentials(creds),
		grpc.WithBlock(),
		grpc.FailOnNonTempDialError(true),
	)
	if err != nil {
		fmt.Println("failed on DialContext")
		panic(err)
	}
	defer conn.Close()

	client := protobuff.NewTestClient(conn)
	stream, err := client.RunClientStream(ctx)
	if err != nil {
		fmt.Println("failed on RunClientStream")
		panic(err)
	}
	for i := 0; i < 100; i++ {
		if err := stream.Send(&protobuff.Request{}); err != nil {
			fmt.Printf("Failed on %d\n", i)
			panic(err)
		}
		time.Sleep(time.Second)
	}
	response, err := stream.CloseAndRecv()
	if err != nil {
		fmt.Println("failed on CloseAndRecv")
		panic(err)
	}
	fmt.Println(response.GetBody())
}
