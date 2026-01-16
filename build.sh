if [[ ! -e $(which go) ]]; then 
    echo "Please install go and put \$HOME/go/bin in path"
fi 
go get github.com/rakyll/statik || exit
statik -f -src=./statik

GOOS=linux GOARCH=amd64 go build statikweb.go 