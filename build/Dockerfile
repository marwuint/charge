FROM golang:rc-alpine3.15 as base

RUN adduser \
    --disabled-password  \
    --gecos "" \
    --home \
    --ingroup glc \
    --no-create-home \
    --shell "/bin/bash" \
    --uid 1000 \
    glc

RUN mkdir -p /app/build
RUN chown -R glc:glc /app

USER glc:glc
WORKDIR /app

FROM base as builder

COPY --chown=glc:glc ../ /app

RUN CGO_ENABLED=0 go build -v ./cmd/server  -mod=vendor -ldflags '-extldflags "-static"' -o /app/server *.go


FROM base as runner

COPY --from=builder /app/server /app/build

USER root
ENTRYPOINT ["/app/build/server"]