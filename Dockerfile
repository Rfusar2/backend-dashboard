FROM ubuntu
WORKDIR ./app
COPY ./local .
CMD ["./local"]
