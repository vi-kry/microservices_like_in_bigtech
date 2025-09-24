package main

import (
	"context"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	//mux := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{}))
	//
	//opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
}
