# check=skip=InvalidDefaultArgInFrom

# Require a pinned input from docker-bake.hcl. There is no floating default.
ARG BASE
FROM ${BASE}

USER root
RUN --mount=type=bind,source=provision,target=/provision \
    sh /provision/ubuntu-upgrade.sh && \
    find /usr -type f -perm /6000 -exec chmod ug-s {} + && \
    chown -R root:root /opt/spark /opt/decom.sh && \
    chmod -R go-w /opt/spark /opt/decom.sh && \
    install -d -o spark -g spark -m 0750 /opt/spark/work-dir /opt/spark/work /opt/spark/logs

USER 185:185
