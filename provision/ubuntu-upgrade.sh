#!/bin/sh
set -eu

export DEBIAN_FRONTEND=noninteractive
apt-get -o APT::Update::Error-Mode=any update
apt-get -y --no-install-recommends upgrade
apt-get clean
rm -rf /var/lib/apt/lists/*
