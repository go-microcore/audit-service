FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/audit-service_linux_${TARGETARCH} /audit-service
ENTRYPOINT ["/audit-service"]
CMD ["help"]
