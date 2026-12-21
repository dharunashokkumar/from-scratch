# Lab env for the Kubernetes track: env "k8s:k3s" in lab.yaml.
# Ubuntu 24.04 (same shell as the Linux track) running a single-node k3s
# cluster INSIDE the lab container. Fully offline: k3s system images and the
# lab images are preloaded from /var/lib/rancher/k3s/agent/images/.
# Build context needs (fetched by build.sh, not committed):
#   k3s                              k3s v1.32.9+k3s1 binary
#   k3s-airgap-images-amd64.tar.zst  k3s system images (coredns, traefik, metrics-server, ...)
#   lab-images.tar                   docker save of the images in images.txt
#   helm                             helm v3.19.0 binary
#   runc                             runc v1.3.3 static binary
# Run: docker run -d --privileged --cgroupns=host --tmpfs /run --tmpfs /var/run \
#        -v /var/lib/rancher/k3s fromscratch/lab-k3s:dev
# --privileged is required (k3s runs containerd and the kubelet inside).
# Keep these on an isolated host/VM. /var/lib/rancher/k3s must be a volume.
FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update -qq \
 && apt-get install -y -qq --no-install-recommends \
      ca-certificates curl jq procps iproute2 iptables less python3-minimal bash-completion \
 && rm -rf /var/lib/apt/lists/*
COPY k3s helm runc /usr/local/bin/
RUN chmod 755 /usr/local/bin/k3s /usr/local/bin/helm /usr/local/bin/runc \
 && ln -s /usr/local/bin/k3s /usr/local/bin/kubectl \
 && ln -s /usr/local/bin/k3s /usr/local/bin/crictl \
 && ln -s /usr/local/bin/k3s /usr/local/bin/ctr \
 && mkdir -p /opt/lab-images /root/.kube
COPY k3s-airgap-images-amd64.tar.zst lab-images.tar containerd-config-v3.toml.tmpl /opt/lab-images/
COPY lab-entrypoint lab-wait /usr/local/bin/
RUN chmod 755 /usr/local/bin/lab-entrypoint /usr/local/bin/lab-wait \
 && echo 'source <(kubectl completion bash); alias k=kubectl; complete -o default -F __start_kubectl k' >> /root/.bashrc
ENV KUBECONFIG=/etc/rancher/k3s/k3s.yaml
WORKDIR /lab
ENTRYPOINT ["/usr/local/bin/lab-entrypoint"]
CMD ["sleep", "infinity"]
