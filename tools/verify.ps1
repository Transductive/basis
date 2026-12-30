$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$plan = docker buildx bake --print | ConvertFrom-Json -AsHashtable
if (!$plan.target.Count) { throw 'No Flink releases selected' }
$scans = Import-Csv dist/scan/comparison.csv
$tests = @{
    smoke = Import-Csv dist/tests/smoke/results.csv
    cluster = Import-Csv dist/tests/cluster/results.csv
}

$rows = foreach ($target in $plan.target.Values) {
    $version = $target.args.FLINK_VERSION
    $scan = @($scans | Where-Object Version -eq $version)
    $upstream = docker image inspect --format '{{.Id}}' $target.args.FLINK_IMAGE
    $local = docker image inspect --format '{{.Id}}' $target.tags[0]
    if ($scan.Count -ne 1 -or $scan[0].ApacheId -ne $upstream -or $scan[0].WolfiId -ne $local) {
        throw "Missing or stale scan for Flink $version"
    }
    $r = $scan[0]
    $links = foreach ($java in 17, 21) {
        foreach ($suite in 'smoke', 'cluster') {
            $case = @($tests[$suite] | Where-Object { $_.Version -eq $version -and $_.Java -eq $java })
            if ($case.Count -ne 1 -or $case[0].Id -ne $local -or $case[0].Status -ne 'PASS') {
                throw "Missing, stale or failed $suite result for Flink $version on Java $java"
            }
            "[$suite](tests/$suite/$version-j$java.log)"
        }
    }
    "| [$version](scan/$version/comparison.md) | $($r.ApacheMB) | $($r.WolfiMB) | $($r.ApacheCVEs) | $($r.WolfiCVEs) | $($links[0]) / $($links[1]) | $($links[2]) / $($links[3]) |"
}
$summary = @(
    '# Basis Flink verification'
    ''
    "All linked tests passed. Image IDs matched the scans and local images at $([DateTime]::UtcNow.ToString('u'))."
    ''
    '| Flink | Apache MB | Wolfi MB | Apache CVEs | Wolfi CVEs | Java 17 | Java 21 |'
    '|:------|----------:|---------:|------------:|-----------:|:--------|:--------|'
    $rows
    ''
    'Sizes are local Docker bytes in decimal MB. CVEs count distinct matches per image.'
    'See the [OS and Java breakdown](scan/comparison.md) for scanner details. A zero means no detected matches.'
)
$summary | Set-Content dist/verification.md
$summary
