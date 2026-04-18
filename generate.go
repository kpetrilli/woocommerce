package woocommerce

//go:generate git submodule update --init --recursive
//go:generate go tool oapi-codegen --generate client --package woocommerce -o client.gen.go woocommerce-api-openapi-specification/woocommerce-rest-api-openapi-specification.yml
//go:generate go tool oapi-codegen --generate types --package woocommerce -o types.gen.go woocommerce-api-openapi-specification/woocommerce-rest-api-openapi-specification.yml
