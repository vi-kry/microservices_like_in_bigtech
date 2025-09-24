module github.com/vi-kry/microservices_like_in_bigtech/gateway

go 1.24.0

toolchain go1.24.7

require (
	github.com/vi-kry/microservices_like_in_bigtech/auth v0.0.1
	github.com/vi-kry/microservices_like_in_bigtech/users v0.0.1
)

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.27.2 // indirect
	golang.org/x/net v0.41.0 // indirect
	golang.org/x/sys v0.33.0 // indirect
	golang.org/x/text v0.28.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20250818200422-3122310a409c // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250818200422-3122310a409c // indirect
	google.golang.org/grpc v1.75.1 // indirect
	google.golang.org/protobuf v1.36.9 // indirect
)

replace (
	github.com/vi-kry/microservices_like_in_bigtech/auth => ../auth
	github.com/vi-kry/microservices_like_in_bigtech/users => ../users
)
