# Mede a RAM e a CPU do Discord Tracker em execução (por padrão, 2 minutos, uma amostra a cada 10 s).
# Uso: .\scripts\medir.ps1 [-Segundos 120]
param([int]$Segundos = 120)
$p = Get-Process discord-tracker -ErrorAction Stop | Select-Object -First 1
$nucleos = [Environment]::ProcessorCount
$ini = $p.CPU; $t0 = Get-Date; $max = 0
for ($i = 0; $i -lt [math]::Max(1, $Segundos / 10); $i++) {
    Start-Sleep 10
    $p = Get-Process -Id $p.Id
    $mb = $p.WorkingSet64 / 1MB; if ($mb -gt $max) { $max = $mb }
    "{0:N1} MB em uso | {1:N1} MB reservado" -f $mb, ($p.PrivateMemorySize64 / 1MB)
}
$dur = ((Get-Date) - $t0).TotalSeconds
"RAM máxima: {0:N1} MB" -f $max
"CPU no período: {0:N3} s de {1:N0} s = {2:N3}% de 1 núcleo ({3:N4}% do PC com {4} núcleos lógicos)" -f ($p.CPU - $ini), $dur, (($p.CPU - $ini) / $dur * 100), (($p.CPU - $ini) / $dur * 100 / $nucleos), $nucleos
