module github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo

go 1.26.0

require (
	github.com/deployagram/deployagram-go/kafka-stack v0.0.0
	github.com/hamba/avro/v2 v2.0.0
	github.com/stretchr/testify v1.11.1
	github.com/twmb/franz-go v1.22.3
	github.com/twmb/franz-go/pkg/kadm v1.17.1
	go.uber.org/mock v0.6.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/deployagram/deployagram-go/api v0.0.0 // indirect
	github.com/deployagram/deployagram-go/environment v0.0.0 // indirect
	github.com/deployagram/deployagram-go/logger-client v0.0.0 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/compress v1.20.3 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pierrec/lz4/v4 v4.1.33 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/twmb/franz-go/pkg/kmsg v1.15.1 // indirect
	golang.org/x/crypto v0.43.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/deployagram/deployagram-go/api => ../../../LANGUAGES/go/deployagram-go/api
	github.com/deployagram/deployagram-go/environment => ../../../LANGUAGES/go/deployagram-go/environment
	github.com/deployagram/deployagram-go/kafka-stack => ../../../LANGUAGES/go/deployagram-go/kafka-stack
	github.com/deployagram/deployagram-go/logger-client => ../../../LANGUAGES/go/deployagram-go/logger-client
)
