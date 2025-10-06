module urus.city

go 1.24.3

require (
	github.com/labstack/echo/v4 v4.13.4
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/labstack/gommon v0.4.2 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.2 // indirect
	golang.org/x/crypto v0.42.0 // indirect
	golang.org/x/net v0.44.0 // indirect
	golang.org/x/sys v0.36.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace github.com/Shopify/sarama => github.com/IBM/sarama v1.46.1

replace github.com/antonmedv/expr => github.com/expr-lang/expr v1.17.6

replace github.com/warthog618/gpiod => github.com/warthog618/go-gpiocdev v0.9.1

replace urus.city/common/go/types/timestamp_ms => /home/anastasiya_9224/urus.city/projects/hardware/common/go/types/timestamp_ms

replace urus.city/common/types/time_helpers => /home/anastasiya_9224/urus.city/projects/hardware/common/go/types/time_helpers

replace urus.city/common/validationx/test_utils => /home/anastasiya_9224/urus.city/projects/hardware/common/go/validationx/test_utils

replace urus.city/projects/hardware/common/adapters/serial => ./common/adapters/serial
