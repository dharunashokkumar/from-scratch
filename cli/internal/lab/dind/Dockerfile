# Lab env for the Docker track: env "docker:dind" in lab.yaml.
# Ubuntu 24.04 (same shell as the Linux track) + its own Docker daemon inside.
# Run: docker run -d --privileged -v /var/lib/docker \
#        -v <cache>/images.tar:/lab-images/images.tar:ro fromscratch/lab-dind
# --privileged is required (dockerd inside). Keep these on an isolated host/VM.
# /var/lib/docker must be a volume (overlay on overlay fails).
FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update -qq \
 && apt-get install -y -qq --no-install-recommends \
      docker.io docker-compose-v2 docker-buildx iptables ca-certificates \
      curl jq procps iproute2 less python3-minimal \
 && rm -rf /var/lib/apt/lists/*
COPY lab-entrypoint /usr/local/bin/lab-entrypoint
WORKDIR /lab
ENTRYPOINT ["/usr/local/bin/lab-entrypoint"]
CMD ["sleep", "infinity"]
