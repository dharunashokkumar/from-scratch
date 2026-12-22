# Reference solution for go-setup-modules-lab (runs with bash -e in /lab).
mkdir -p /lab/hello
cd /lab/hello
go mod init example.com/hello
cat > main.go <<'GO'
package main

import "fmt"

func main() {
	fmt.Println("Hello, Ravi")
}
GO
go run .
go build -o hello
./hello
cat > greet.go <<'GO'
package main

// greet builds the welcome line for one customer.
func greet(name string) string {
	return "Hello, " + name
}
GO
cat > main.go <<'GO'
package main

import "fmt"

func main() {
	fmt.Println(greet("Ravi"))
}
GO
gofmt -l .
go vet ./...
go build -o hello
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o hello-arm64
go version -m hello-arm64 | grep GOARCH
