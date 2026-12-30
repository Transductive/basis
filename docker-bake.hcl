group "default" {
  targets = ["flink-jvm"]
}

target "flink-jvm" {
  dockerfile = "containers/apache-flink/wolfi.Dockerfile"
  tags = [
    "basis/flink-jvm:2.4.0-java21-wolfi",
    "basis/flink-jvm:s240-j21-wolfi",
  ]
}

group "legacy" {
  targets = ["spark3", "spark4", "flink1", "flink2"]
}

target "spark3" {
  dockerfile = "containers/spark/Dockerfile"
  args = {
    BASE = "docker.io/apache/spark:3.5.10-scala2.12-java17-ubuntu@sha256:41da384441fd153220c33f6a73f95a7b44ae0a2ecf188d57cf265eec465b9dd8"
  }
  tags = ["basis/spark:3.5.10-java17"]
}

target "spark4" {
  dockerfile = "containers/spark/Dockerfile"
  args = {
    BASE = "docker.io/apache/spark:4.3.0-scala2.13-java17-ubuntu@sha256:567a3440f060026fe22e9f893e698470d4453efb58224b372c87dc64c9a80eba"
  }
  tags = ["basis/spark:4.3.0-java17"]
}

target "flink1" {
  dockerfile = "containers/flink/Dockerfile"
  args = {
    BASE = "docker.io/apache/flink:1.20.6-scala_2.12-java17@sha256:6c4a503eff6606a7bc6b75a5c5c93591f895ac32afdf26c732c28e8db40047af"
  }
  tags = ["basis/flink:1.20.6-java17"]
}

target "flink2" {
  dockerfile = "containers/flink/Dockerfile"
  args = {
    BASE = "docker.io/apache/flink:2.4.0-scala_2.12-java17@sha256:957c4f37e8728a30bf91029732b008694512bd55573e8db523d668f12023a50a"
  }
  tags = ["basis/flink:2.4.0-java17"]
}
