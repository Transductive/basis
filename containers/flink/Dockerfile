# check=skip=InvalidDefaultArgInFrom

# Require a pinned input from docker-bake.hcl. There is no floating default.
ARG BASE
FROM ${BASE}

USER root
# Flink 1 ships some directories with mode 0700. Preserve group access
# to the runtime and allow startup to write config, logs and plugin links.
RUN --mount=type=bind,source=provision,target=/provision \
    sh /provision/ubuntu-upgrade.sh && \
    find /usr -type f -perm /6000 -exec chmod ug-s {} + && \
    chown -R root:flink /opt/flink && \
    chmod -R g+rX,go-w /opt/flink && \
    chown -R flink:flink /opt/flink/conf /opt/flink/log /opt/flink/plugins

USER 9999:9999
