FROM ubuntu
WORKDIR /app
COPY ./local ./DASHBOARD.db ./
CMD ["./local"]
