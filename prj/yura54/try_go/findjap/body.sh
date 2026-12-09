
if [ "$1" = "run" ]; then
    go run . $*
elif [ "$1" = "win" ]; then
    GOOS=windows GOARCH=amd64 go build -o find-jap.exe .
else
    go build -o find-jap .
fi



