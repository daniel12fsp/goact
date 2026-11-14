FROM golang:1.26.2-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    dbus-x11 \
    fonts-dejavu-core \
    git \
    libwayland-dev \
    libxkbcommon-dev \
    mesa-utils \
    pkg-config \
    sudo \
    wayland-utils \
    x11-apps \
    x11-utils \
    x11-xserver-utils \
    xauth \
    xvfb \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd --gid 1000 vscode \
    && useradd --uid 1000 --gid vscode --create-home --shell /bin/bash vscode \
    && printf 'vscode ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/vscode \
    && chmod 0440 /etc/sudoers.d/vscode \
    && install -d -m 0700 -o vscode -g vscode /home/vscode/.runtime \
    && install -d -m 1777 /tmp/.X11-unix \
    && chown -R vscode:vscode /go

USER vscode
WORKDIR /workspaces/goact
