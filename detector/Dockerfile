# The model and the libraries are pinned by hash: another file stops the build.

FROM scratch AS model
ARG WOLF=https://huggingface.co/patronus-studio/wolf-defender-prompt-injection/resolve/5b63e45c79e11f54abb9bb2bcff1b0e2b45338f6
ADD --chmod=444 --checksum=sha256:a42c2d8776ac8fe359491499a8181650b496affa1250132ffca618c54c2b9d90 ${WOLF}/onnx/onnx_fp32/model.onnx /model/model.onnx
ADD --chmod=444 --checksum=sha256:609d8f4c067cd3950f88594c5a802616cea245823836ef5848ee4fc40aab5b6f ${WOLF}/tokenizer.json /model/tokenizer.json

FROM scratch AS libraries-amd64
ADD --checksum=sha256:cc5c72baf5ae5c8238a6841f0897227be2d02826b9cf98eaf02fdefaeeb03a57 https://github.com/microsoft/onnxruntime/releases/download/v1.31.0/onnxruntime-linux-x64-1.31.0.tgz /onnxruntime.tgz
ADD --checksum=sha256:72556cdca798dd4ea7cdaba308e5f0d68a8cb93b67c96edf485b7a0edd7b07f4 https://github.com/daulet/tokenizers/releases/download/v1.27.0/libtokenizers.linux-amd64.tar.gz /tokenizers.tgz

FROM scratch AS libraries-arm64
ADD --checksum=sha256:c5b8b3cca31f3d643a3b313b8f42e2d0f16a4fcefd02cda343d97bd5306afaab https://github.com/microsoft/onnxruntime/releases/download/v1.31.0/onnxruntime-linux-aarch64-1.31.0.tgz /onnxruntime.tgz
ADD --checksum=sha256:e96545ad05930c26f51f63d932ee6d3bbd32bbed149e102c5290d587a2293067 https://github.com/daulet/tokenizers/releases/download/v1.27.0/libtokenizers.linux-arm64.tar.gz /tokenizers.tgz

ARG TARGETARCH
FROM libraries-${TARGETARCH} AS libraries

FROM golang:1.27-bookworm AS build
COPY --from=libraries / /tmp/libraries/
RUN tar xzf /tmp/libraries/tokenizers.tgz -C /usr/lib \
    && tar xzf /tmp/libraries/onnxruntime.tgz -C /tmp \
    && cp -L /tmp/onnxruntime-linux-*/lib/libonnxruntime.so /usr/lib/
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -trimpath -ldflags='-s -w' -o /detector .

FROM build AS test
COPY --from=model /model /model
COPY testdata ./testdata
RUN go vet ./... && go test -race -count=1 ./...

FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=model /model /model
COPY --from=build /usr/lib/libonnxruntime.so /usr/lib/
COPY --from=build /detector /detector
ENTRYPOINT ["/detector"]
