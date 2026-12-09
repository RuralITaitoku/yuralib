set -x

if [ "$1" = "run" ]; then
    go run .
elif [ "$1" = "install" ] ; then
    [ -f "./findjap" ] && cp ./findjap ~/bin
    [ -f "./findjap.exe" ] && cp ./findjap.exe ~/bin
elif [ "$OS" = "Windows_NT" ] ; then
    go build -o findjap.exe .
else
    go build -o findjap .
fi
