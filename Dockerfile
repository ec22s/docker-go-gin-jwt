FROM golang:latest

WORKDIR /app
COPY ./app .
COPY ./docker-init.sh /tmp/init.sh
RUN chmod 744 /tmp/init.sh
CMD ["/tmp/init.sh"]
