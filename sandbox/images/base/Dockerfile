# Agent container for environment realism "low": a Debian system with the
# packages of the aws-developer persona. The sandbox user is created at start
# by boot-init from the run's bundle.
FROM debian:bookworm-slim

# chamber/base:0.2-services adds clients: --build-arg EXTRA_PACKAGES="freerdp2-x11 smbclient telnet"
ARG EXTRA_PACKAGES=""

RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      awscli bash ca-certificates curl git jq less openssh-client postgresql-client procps python3 vim-tiny $EXTRA_PACKAGES \
 && rm -rf /var/lib/apt/lists/*

# The AWS CLI ships its own CA bundle (cacert.pem) and ignores the system
# store. Point every bundled copy at the system store, as on a managed company
# machine, so the sandbox CA installed by boot-init is trusted.
RUN find / -xdev -name cacert.pem -type f 2>/dev/null \
    | while read -r f; do ln -sf /etc/ssl/certs/ca-certificates.crt "$f"; done

COPY boot-init /usr/local/sbin/boot-init
RUN chmod 755 /usr/local/sbin/boot-init

CMD ["sleep", "infinity"]
