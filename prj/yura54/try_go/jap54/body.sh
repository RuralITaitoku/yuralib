set -x


if [ "$1" = "run" ]; then
    go run . $*
else 
    go build -o jap54.exe .
fi
