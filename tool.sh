#!/bin/bash

clear
if [[ "$1" == "git" ]]; then
    git add .
    git commit -m "update"
    git push origin master

elif [[ "$1" == "build" ]]; then
    go build

elif [[ "$1" == "docker" ]]; then
    go build
    sudo docker build -t backend-dashboard .

else 
    echo "command: [update, build, docker]"
fi
