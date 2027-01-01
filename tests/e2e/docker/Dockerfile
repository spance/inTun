FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY tests/e2e/go.mod tests/e2e/go.sum ./tests/e2e/
RUN go mod download && go mod download -C tests/e2e
COPY cmd ./cmd
COPY internal ./internal
COPY tests/e2e ./tests/e2e
RUN CGO_ENABLED=0 go build -trimpath -mod=readonly -o /out/intun ./cmd/intun
RUN go test -C tests/e2e -mod=readonly -trimpath -c -o /out/acceptance .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends openssh-server \
    && rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_* \
    && useradd --create-home --shell /bin/sh tester
COPY --from=build /out/ /usr/local/bin/
ENV INTUN_E2E_BIN=/usr/local/bin/intun
USER tester
WORKDIR /home/tester
ENTRYPOINT ["/usr/local/bin/acceptance"]
CMD ["-test.v", "-test.timeout=9m", "-test.skip=^TestSoak$"]
