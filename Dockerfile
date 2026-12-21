FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --chown=1000:1000 api /app/api
COPY --chown=1000:1000 dict dict
ENV HOST=0.0.0.0 GOMEMLIMIT=370MiB
USER 1000:1000
CMD ["/app/api"]
