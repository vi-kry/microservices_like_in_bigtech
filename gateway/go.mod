module github.com/vi-kry/microservices_like_in_bigtech/gateway

go 1.24.0

toolchain go1.24.7

require (
	github.com/vi-kry/microservices_like_in_bigtech/auth v0.0.1
	github.com/vi-kry/microservices_like_in_bigtech/chat v0.0.1
	github.com/vi-kry/microservices_like_in_bigtech/social v0.0.1
	github.com/vi-kry/microservices_like_in_bigtech/users v0.0.1
)

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.27.3 // indirect
	golang.org/x/net v0.42.0 // indirect
	golang.org/x/sys v0.34.0 // indirect
	golang.org/x/text v0.29.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20250929231259-57b25ae835d4 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250929231259-57b25ae835d4 // indirect
	google.golang.org/grpc v1.76.0 // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace (
	github.com/vi-kry/microservices_like_in_bigtech/auth => ../auth
	github.com/vi-kry/microservices_like_in_bigtech/chat => ../chat
	github.com/vi-kry/microservices_like_in_bigtech/social => ../social
	github.com/vi-kry/microservices_like_in_bigtech/users => ../users
)
