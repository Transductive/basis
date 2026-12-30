param([switch]$Cluster)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$plan = docker buildx bake --print | ConvertFrom-Json -AsHashtable
$suite = if ($Cluster) { 'cluster' } else { 'smoke' }
$out = New-Item -ItemType Directory -Force "dist/tests/$suite"
$cases = foreach ($target in $plan.target.Values) {
    $tags = $target.tags
    $ids = docker image inspect --format '{{.Id}}' @tags
    if ($tags.Count -ne 2 -or @($ids | Select-Object -Unique).Count -ne 1) {
        throw "Missing or mismatched image aliases for $tags"
    }
    foreach ($java in 17, 21) {
        [pscustomobject]@{
            Version = $target.args.FLINK_VERSION
            Image = $tags[0]
            Id = $ids[0]
            Java = $java
        }
    }
}
if (!$cases) { throw 'No Flink releases selected' }

# One log per case, so one failed release does not hide the rest of the matrix.
$runner = Join-Path $PSScriptRoot 'flink-case.ps1'
$results = $cases | ForEach-Object -Parallel {
    $case = $_
    $log = Join-Path $using:out "$($case.Version)-j$($case.Java).log"
    $status = 'PASS'
    try {
        & $using:runner -Image $case.Image -Version $case.Version -Java $case.Java -Cluster:$using:Cluster *> $log
    } catch {
        $status = 'FAIL'
        "$_ $($_.ScriptStackTrace)" | Add-Content $log
    }
    Write-Host "$status $using:suite Flink $($case.Version) Java $($case.Java) ($log)"
    $case | Add-Member -NotePropertyName Status -NotePropertyValue $status -PassThru
} -ThrottleLimit 2
$results | Sort-Object Version,Java | Export-Csv "$out/results.csv"
if ($results.Count -ne $cases.Count -or $results.Status -contains 'FAIL') {
    throw "Incomplete or failed $suite tests. See $out"
}
