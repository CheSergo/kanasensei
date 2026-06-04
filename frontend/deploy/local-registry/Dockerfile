# Local Distribution registry ("docker hub") for dev — run on your WSL2 host.
# Uses official image binaries; Dockerfile pins version and installs custom config only.
FROM registry:2

COPY config.yml /etc/docker/registry/config.yml

EXPOSE 5000
