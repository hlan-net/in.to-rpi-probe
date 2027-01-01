FROM scratch
ARG TARGETARCH
LABEL org.opencontainers.image.source="https://github.com/hlan-net/in.to-rpi-probe"
LABEL org.opencontainers.image.licenses="Apache-2.0"
COPY dist/linux-${TARGETARCH}/in.to-rpi-probe /usr/bin/in.to-rpi-probe
USER 65532:65532
ENTRYPOINT ["/usr/bin/in.to-rpi-probe"]
CMD ["--stdio"]
