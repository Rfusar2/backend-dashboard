#!/bin/bash


if [[ "$1" -eq "git" ]]; then
    git add .
    git commit -m "update"
    git push origin master

elif [[ "$1" -eq "build" ]]; then
    go build

elif [[ "$1" -eq "docker" ]]; then
    sudo docker build -t backend-dashboard .

else 
    echo "command: [update, build, docker]"
fi
