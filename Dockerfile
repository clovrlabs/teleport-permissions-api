FROM golang:1.26.4@sha256:792443b89f65105abba56b9bd5e97f680a80074ac62fc844a584212f8c8102c3 as build

WORKDIR /go/src/app
COPY . .

RUN go mod download
RUN go vet -v
RUN go test -v

RUN CGO_ENABLED=0 go build -o /go/bin/app

FROM public.ecr.aws/gravitational/teleport-distroless:16@sha256:fabe4a96fa8c5a19f259c96a1e77bb826026f952db6e562fb6ee39d470babfe1

COPY --from=build /go/bin/app /

EXPOSE 3000

ENTRYPOINT [ "/app" ]