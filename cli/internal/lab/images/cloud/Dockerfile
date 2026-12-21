# Lab env for the Cloud track: env "docker:cloud-sim" in lab.yaml.
# Ubuntu 24.04 + a fake AWS (moto server on localhost:4566) + AWS CLI v2 +
# Terraform with providers preloaded (offline filesystem mirror) + jq +
# policy-eval (a small IAM policy evaluator for IAM reasoning labs).
# Nothing here talks to real AWS and nothing costs money. No internet needed
# at lab time; the build itself downloads the tools.
# Run: docker run -d --init --name <lab> fromscratch/lab-cloud  (unprivileged)
FROM ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
ARG TF_VERSION=1.17.3
ARG TF_AWS=6.75.0
ARG TF_LOCAL=2.9.1
ARG TF_RANDOM=3.9.1
ARG TF_NULL=3.3.2
ARG MOTO_VERSION=5.2.7
RUN apt-get update -qq \
 && apt-get install -y -qq --no-install-recommends \
      python3 python3-venv python3-yaml ca-certificates curl unzip jq less \
      procps iproute2 dnsutils nano vim-tiny bash-completion \
 && rm -rf /var/lib/apt/lists/*
# Fake AWS: moto in server mode (S3, IAM, STS, EC2/VPC, ELBv2, Auto Scaling,
# RDS, Route 53, Lambda (no invoke), ECS, EKS, CloudWatch, Logs, DynamoDB, SQS, SNS).
RUN python3 -m venv /opt/moto \
 && /opt/moto/bin/pip install -q "moto[server]==${MOTO_VERSION}" \
 && ln -s /opt/moto/bin/moto_server /usr/local/bin/moto_server \
 && rm -rf /root/.cache/pip
# AWS CLI v2
RUN curl -fsSL -o /tmp/awscli.zip https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip \
 && unzip -q /tmp/awscli.zip -d /tmp \
 && /tmp/aws/install \
 && rm -rf /tmp/aws /tmp/awscli.zip
# Terraform + providers in a filesystem mirror, so `terraform init` works offline.
RUN curl -fsSL -o /tmp/tf.zip https://releases.hashicorp.com/terraform/${TF_VERSION}/terraform_${TF_VERSION}_linux_amd64.zip \
 && unzip -q /tmp/tf.zip -d /usr/local/bin terraform && rm /tmp/tf.zip \
 && for p in aws:${TF_AWS} local:${TF_LOCAL} random:${TF_RANDOM} null:${TF_NULL}; do \
      n=${p%%:*}; v=${p##*:}; \
      d=/usr/share/terraform/plugins/registry.terraform.io/hashicorp/$n/$v/linux_amd64; mkdir -p $d; \
      curl -fsSL -o /tmp/p.zip \
        https://releases.hashicorp.com/terraform-provider-$n/$v/terraform-provider-${n}_${v}_linux_amd64.zip; \
      unzip -q /tmp/p.zip -d $d && rm /tmp/p.zip; \
    done
# Unpacked mirror: `terraform init` symlinks the provider instead of copying ~700 MB per lab.
COPY terraformrc /etc/terraformrc
COPY policy-eval /usr/local/bin/policy-eval
COPY lab-entrypoint /usr/local/bin/lab-entrypoint
COPY aws-env.sh /etc/profile.d/aws-env.sh
RUN chmod 755 /usr/local/bin/policy-eval /usr/local/bin/lab-entrypoint
# Every shell (learner, setup, check) talks to the fake AWS, never to real AWS.
ENV TF_CLI_CONFIG_FILE=/etc/terraformrc \
    AWS_ENDPOINT_URL=http://localhost:4566 \
    AWS_ACCESS_KEY_ID=test \
    AWS_SECRET_ACCESS_KEY=test \
    AWS_DEFAULT_REGION=ap-south-1 \
    AWS_REGION=ap-south-1 \
    AWS_PAGER= \
    TF_IN_AUTOMATION=1 \
    CHECKPOINT_DISABLE=1
WORKDIR /lab
ENTRYPOINT ["/usr/local/bin/lab-entrypoint"]
CMD ["sleep", "infinity"]
