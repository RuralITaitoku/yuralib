set -x

if [ "$1" = "run" ]; then
    set +x
    echo run
elif [[ "$1" == *.png ]]; then
    "/c/Program Files/Google/Chrome/Application/chrome.exe" $(realpath.exe $1)
elif [ "$1" = "install" ]; then
    echo install
    cp ./findimg.exe ~/bin
elif [ "$OS" = "Windows_NT" ] ; then
    go build -o findimg.exe .
else
    go build -o findimg .
fi
