# Pin the same Apache Java 21 distribution used for each scan.
variable "FLINK_RELEASES" {
  type = map(string)
  default = {
    "2.0.0" = "sha256:797d09501ecba3dfcbb74bf941cb6a7cc0a18b4f163c7f7e61264873d5caedfd"
    "2.0.1" = "sha256:9c98b81e63ace958eb7289c7e41ce8f47407352e52ca6713203c6554c56e9cb0"
    "2.0.2" = "sha256:9d1eb0660243ccca2fadeb6b2d477107ebb26d6f688066e8d3cb7bebcf9339ff"
    "2.1.0" = "sha256:6c2f759903dc20f0b2e5382584d9150c60b3d67aa067c25bf6eb68b27bc586f5"
    "2.1.1" = "sha256:e58c0ab612594c1a2ba4af714f3137b64c407f87ee6439d970458ceef7afe9a4"
    "2.1.2" = "sha256:ee262cb8aedffe07e3affcc6d1bff0adb326e54270aaca6b6e3a584112a324c9"
    "2.1.3" = "sha256:389f4aee0c3f165c96fca130edcb9bece832b2ad1878e9266089ac2a433d808d"
    "2.2.0" = "sha256:b66b4cda7fdeca73bc2a4f6f5ab196702e88a560c62633456ea1ae5f761a8cca"
    "2.2.1" = "sha256:bd52372dd34948b05585c2be82b77827711e089a60f9d83fe49d9ffb4abfc60e"
    "2.2.2" = "sha256:09630815a8401d4c54c2348958f77bf8ef0b5bf874ba94a9ac666e40ae579f43"
    "2.3.0" = "sha256:83a4c4d3ab3778558e57864a2bc06115a634332ef2c06596ef8a95ba324aba2d"
    "2.3.1" = "sha256:ffa2c9b4449f0538ade31a8e6893de7c4780e8fa991f1a6f1744c18504d74ea8"
    "2.4.0" = "sha256:19cf676469fd60b80d01be079782667c96ae4311903a3bad8455cf21983c0783"
  }
}

# Leave empty to build and verify every release.
variable "FLINK_VERSION" {
  default = ""
}

variable "SPARK_RELEASES" {
  type = map(string)
  default = {
    "4.1.4" = "sha256:847f91f8bb2f28d632064dfe632d423020f8fd60b27c7704c0e5bf5b0c6432c7"
  }
}

variable "SPARK_VERSION" {
  default = ""
  validation {
    condition = SPARK_VERSION == "" || FLINK_VERSION == ""
    error_message = "Select either SPARK_VERSION or FLINK_VERSION."
  }
}

group "default" {
  targets = FLINK_VERSION != "" ? ["flink-jvm"] : SPARK_VERSION != "" ? ["spark-jvm-python3"] : ["flink-jvm", "spark-jvm-python3"]
}

target "spark-jvm-python3" {
  name = "spark-${replace(version, ".", "-")}"
  matrix = {
    version = SPARK_VERSION == "" ? keys(SPARK_RELEASES) : [SPARK_VERSION]
  }
  dockerfile = "containers/apache-spark/wolfi.Dockerfile"
  args = {
    SPARK_IMAGE = "docker.io/apache/spark:${version}-scala2.13-java21-python3-ubuntu@${SPARK_RELEASES[version]}"
    SPARK_VERSION = version
  }
  tags = ["basis/spark-jvm-python3:${version}", "basis/spark-jvm-python3:${version}-wolfi"]
}

target "flink-jvm" {
  name = "flink-${replace(version, ".", "-")}"
  matrix = {
    version = FLINK_VERSION == "" ? keys(FLINK_RELEASES) : [FLINK_VERSION]
  }
  dockerfile = "containers/apache-flink/wolfi.Dockerfile"
  args = {
    FLINK_IMAGE = "docker.io/apache/flink:${version}-java21@${FLINK_RELEASES[version]}"
    FLINK_VERSION = version
  }
  tags = [
    # Wolfi remains the default for these release lines.
    "basis/flink-jvm:${version}",
    "basis/flink-jvm:${version}-wolfi",
  ]
}
