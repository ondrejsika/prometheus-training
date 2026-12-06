FROM golang as build
WORKDIR /build
RUN git clone https://github.com/prometheus/client_golang.git && \
  cd client_golang/examples/random && \
  go build

FROM debian:13
COPY --from=build /build/client_golang/examples/random /
CMD ["/random", "-listen-address=:80"]
EXPOSE 80
