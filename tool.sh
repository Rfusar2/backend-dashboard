#!/bin/bash

clear
if [[ "$1" == "git" ]]; then
    git add .
    git commit -m "update"
    git push origin master

elif [[ "$1" == "run" ]]; then
    if ! go build 2>&1;then 
        exit 1
    fi
    ./local

elif [[ "$1" == "docker" ]]; then
    if ! go build 2>&1;then 
        exit 1
    fi
    sudo docker build -t backend-dashboard .

else 
    echo "command: [update, build, docker]"
fi
