FROM node:24-bookworm-slim AS node

FROM golang:1.26.2-bookworm

COPY --from=node /usr/local/ /usr/local/

ARG PI_VERSION=1.5.2

# Build with the image's Go version; upstream v1 binaries use an older toolchain.
RUN GOBIN=/go/bin GOTOOLCHAIN=local go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    dbus-daemon \
    dbus-x11 \
    fonts-dejavu-core \
    git \
    grim \
    libgl1-mesa-dri \
    libwayland-dev \
    libxkbcommon-dev \
    mesa-utils \
    pkg-config \
    python3 \
    sudo \
    sway \
    wayland-utils \
    wtype \
    x11-apps \
    x11-utils \
    x11-xserver-utils \
    xauth \
    xvfb \
    && rm -rf /var/lib/apt/lists/*

RUN npm install --global "@earendil-works/pi-coding-agent@${PI_VERSION}"

RUN groupadd --gid 1000 vscode \
    && useradd --uid 1000 --gid vscode --create-home --shell /bin/bash vscode \
    && printf 'vscode ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/vscode \
    && chmod 0440 /etc/sudoers.d/vscode \
    && install -d -m 0700 -o vscode -g vscode /home/vscode/.runtime \
    && install -d -m 1777 /tmp/.X11-unix \
    && chown -R vscode:vscode /go

USER vscode
RUN pi --version
WORKDIR /workspaces/goact
