group "default" {
  targets = ["flink-jvm"]
}

target "flink-jvm" {
  dockerfile = "containers/apache-flink/wolfi.Dockerfile"
  tags = [
    "basis/flink-jvm:2.4.0-wolfi",
    "basis/flink-jvm:s240-wolfi",
  ]
}
