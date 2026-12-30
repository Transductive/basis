$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$plan = docker buildx bake --print | ConvertFrom-Json -AsHashtable
New-Item -ItemType Directory -Force dist | Out-Null
$outputs = foreach ($name in $plan.target.Keys) {
    $version = $plan.target[$name].args.FLINK_VERSION
    '--set'
    "$name.output=type=oci,dest=dist/flink-jvm-$version-wolfi.tar"
}
docker buildx bake --jobs 3 @outputs
