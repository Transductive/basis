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
