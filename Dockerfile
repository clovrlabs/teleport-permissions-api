FROM golang as build

WORKDIR /go/src/app
COPY . .

RUN go mod download
RUN go vet -v
RUN go test -v

RUN CGO_ENABLED=0 go build -o /go/bin/app

FROM public.ecr.aws/gravitational/teleport-distroless:16

COPY --from=build /go/bin/app /

EXPOSE 3000

ENTRYPOINT [ "/app" ]