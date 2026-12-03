set -x
if [ "$1" = "run" ]; then
    go run .
elif [ "$1" = "clean" ]; then
    go clean --cache
else
    if [ "$OS" = "Windows_NT" ]; then
        go build -o clip2img.exe .
    else
        go build -o clip2img .
    fi

fi
