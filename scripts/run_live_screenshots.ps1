$ErrorActionPreference = "Stop"
$root = "d:\Apps Development\Jobtex"
$demoDir = "C:\Users\pipet\.gemini\antigravity\brain\e5cdac4c-aadb-466a-8808-10998ed93704\scratch\live-demo-$(Get-Date -Format 'HHmmss')"
New-Item -ItemType Directory -Force -Path "$demoDir\data", "$demoDir\keys", "$demoDir\skills" | Out-Null

$procs = @()
try {
  Write-Host "[demo] Starting Playwright Browser Service (:9388)..."
  $env:BROWSER_PORT = "9388"
  $env:BROWSER_BIND_ADDR = "127.0.0.1"
  $env:BROWSER_HEADLESS = "true"
  $env:JOBTEX_DATA_DIR = "$demoDir\data"
  $env:BROWSER_ALLOW_PRIVATE_HOSTS = "127.0.0.1:9388,localhost:9388"
  $pBrowser = Start-Process -FilePath "node" -ArgumentList "dist/index.js" -WorkingDirectory "$root\browser-service" -PassThru -WindowStyle Hidden
  $procs += $pBrowser

  Write-Host "[demo] Starting Next.js Production Frontend (:3000)..."
  $env:PORT = "3000"
  $env:JOBTEX_API_INTERNAL_URL = "http://127.0.0.1:9387"
  $pWeb = Start-Process -FilePath "npm.cmd" -ArgumentList "start" -WorkingDirectory "$root\frontend" -PassThru -WindowStyle Hidden
  $procs += $pWeb

  Write-Host "[demo] Starting Go Core Backend + Embedded PostgreSQL 16 (:9387)..."
  $env:JOBTEX_LISTEN_ADDR = "127.0.0.1:9387"
  $env:JOBTEX_FRONTEND_PROXY_URL = "http://127.0.0.1:3000"
  $env:JOBTEX_EMBEDDED_PG = "true"
  $env:JOBTEX_EMBEDDED_PG_PORT = "55488"
  $env:JOBTEX_DATA_DIR = "$demoDir\data"
  $env:JOBTEX_KEY_DIR = "$demoDir\keys"
  $env:JOBTEX_SKILL_DIR = "$root\skills"
  $env:JOBTEX_BROWSER_SERVICE_URL = "http://127.0.0.1:9388"
  $env:JOBTEX_ALLOW_PRIVATE_ENDPOINTS = "127.0.0.1:9388,localhost:9388,127.0.0.1:11434,localhost:11434"
  $env:JOBTEX_ADMIN_EMAIL = "admin@jobtex.local"
  $env:JOBTEX_ADMIN_PASSWORD = "AdminPass!2026"
  $pBack = Start-Process -FilePath "$root\backend\jobtex.exe" -WorkingDirectory "$root\backend" -PassThru -WindowStyle Hidden
  $procs += $pBack

  # Wait for all services
  foreach ($url in @("http://127.0.0.1:9388/health", "http://127.0.0.1:3000/login", "http://127.0.0.1:9387/api/health")) {
    $ok = $false
    for ($i = 0; $i -lt 60; $i++) {
      try {
        $r = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 2
        if ($r.StatusCode -eq 200) { $ok = $true; break }
      } catch {}
      Start-Sleep -Milliseconds 1000
    }
    if (-not $ok) { throw "Timed out waiting for $url" }
    Write-Host "[demo] Ready: $url"
  }

  # Authenticate and populate genuine live autonomous workflow data
  $login = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/auth/login" -ContentType "application/json" -Body '{"email":"admin@jobtex.local","password":"AdminPass!2026"}'
  $tok = $login.token
  $hdr = @{ Authorization = "Bearer $tok" }

  # Update & approve candidate profile
  Invoke-RestMethod -Method Put -Uri "http://127.0.0.1:9387/api/candidate" -Headers $hdr -ContentType "application/json" -Body (@{
    full_name = "Alex Weber"
    headline = "Senior Cloud Security & DevSecOps Engineer"
    email = "alex.weber@example.de"
    telephone = "+49 30 98765432"
    country = "Germany"
    city = "Berlin"
    linkedin_url = "https://www.linkedin.com/in/alex-cybersec/"
    professional_summary = "Cybersecurity Engineer with 6+ years building AWS cloud security, Zero Trust, Kubernetes hardening, WAF/DDoS protection, SIEM detection engineering, and DevSecOps CI/CD."
    current_role = "Senior Cloud Security Engineer"
    years_of_experience = 6
    notice_period = "1 month"
    approve_profile = $true
  } | ConvertTo-Json) | Out-Null

  # Connect LinkedIn URL & import realistic LinkedIn JSON export
  Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/candidate/linkedin/connect" -Headers $hdr -ContentType "application/json" -Body '{"profile_url":"https://www.linkedin.com/in/alex-cybersec/"}' | Out-Null

  $liJson = @{
    full_name = "Alex Weber"
    headline = "Senior Cloud Security & DevSecOps Engineer"
    email = "alex.weber@example.de"
    country = "Germany"
    city = "Berlin"
    linkedin_url = "https://www.linkedin.com/in/alex-cybersec/"
    professional_summary = "Senior Cloud Security Engineer specializing in AWS, Zero Trust, Kubernetes, WAF, SIEM, DevSecOps, Python, and Incident Response."
    current_role = "Senior Cloud Security Engineer"
    years_of_experience = 6
    skills = @(
      @{ name = "AWS"; category = "technical"; proficiency = "expert" },
      @{ name = "Kubernetes"; category = "technical"; proficiency = "expert" },
      @{ name = "Zero Trust"; category = "technical"; proficiency = "expert" },
      @{ name = "SIEM"; category = "technical"; proficiency = "expert" },
      @{ name = "WAF"; category = "technical"; proficiency = "advanced" },
      @{ name = "DevSecOps"; category = "technical"; proficiency = "expert" },
      @{ name = "Docker"; category = "technical"; proficiency = "expert" },
      @{ name = "Python"; category = "technical"; proficiency = "advanced" },
      @{ name = "Linux"; category = "technical"; proficiency = "expert" },
      @{ name = "CI/CD"; category = "technical"; proficiency = "advanced" },
      @{ name = "Vulnerability Management"; category = "technical"; proficiency = "advanced" },
      @{ name = "Security Architecture"; category = "technical"; proficiency = "advanced" },
      @{ name = "Incident Response"; category = "technical"; proficiency = "advanced" },
      @{ name = "Network Security"; category = "technical"; proficiency = "advanced" }
    )
    experience = @(
      @{ employer = "SecureCloud GmbH"; job_title = "Senior Cloud Security Engineer"; location = "Berlin"; start_date = "2022"; end_date = "Present"; is_current = $true; responsibilities = @("Architected AWS Zero Trust WAF and Kubernetes security reducing critical findings by 70%") },
      @{ employer = "CyberOps Berlin AG"; job_title = "IT Security Engineer"; location = "Berlin"; start_date = "2019"; end_date = "2022"; is_current = $false; responsibilities = @("Managed SIEM/SOAR detection engineering and automated DevSecOps CI/CD pipelines") }
    )
    education = @(@{ institution = "TU Berlin"; degree = "M.Sc."; field_of_study = "Computer Science"; start_date = "2017"; end_date = "2019" })
    certifications = @(@{ name = "CISSP"; issuer = "ISC2"; issue_date = "2023" }, @{ name = "AWS Certified Security - Specialty"; issuer = "AWS"; issue_date = "2024" })
    languages = @(@{ language = "English"; proficiency = "Fluent (C2)" }, @{ language = "German"; proficiency = "Professional (C1)" })
  } | ConvertTo-Json -Depth 6
  $liFile = "$demoDir\linkedin_export.json"
  Set-Content -Path $liFile -Value $liJson -Encoding UTF8
  curl.exe -fsS -H "Authorization: Bearer $tok" -F "file=@$liFile" "http://127.0.0.1:9387/api/candidate/linkedin/import" | Out-Null

  # Generate Master CV
  Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/candidate/cv/generate" -Headers $hdr -ContentType "application/json" -Body '{"role_focus":"Senior Cloud Security Engineer","language":"en","template":"executive_eu"}' | Out-Null

  # Launch real autonomous task targeting Mock Employer Lab
  $task = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/tasks" -Headers $hdr -ContentType "application/json" -Body (@{
    name = "European Cybersecurity Autonomous Campaign"
    instruction = "Visit http://127.0.0.1:9388/mock-employer and find Cybersecurity Engineer, Cloud Security Engineer, and DevSecOps roles in Germany and Austria."
    custom_urls = @("http://127.0.0.1:9388/mock-employer")
    selected_portals = @()
    min_match_threshold = 60
    target_applications = 2
    worker_concurrency = 3
    submission_policy = "fill_and_approve"
    auto_start = $true
  } | ConvertTo-Json)

  Write-Host "[demo] Autonomous Task $($task.id) running; waiting for Playwright staged applications..."
  $apps = @()
  for ($i = 0; $i -lt 40; $i++) {
    $res = Invoke-RestMethod -Uri "http://127.0.0.1:9387/api/applications?status=pending_approval" -Headers $hdr
    if ($res.applications.Count -ge 2) { $apps = $res.applications; break }
    Start-Sleep -Seconds 1
  }
  if ($apps.Count -ge 1) {
    Write-Host "[demo] Authorizing first application ($($apps[0].id)) so we show both Submitted (Verified) AND Pending Approval!"
    Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/applications/$($apps[0].id)/approve" -Headers $hdr -ContentType "application/json" -Body '{"note":"Approved for live verification"}' | Out-Null
    Start-Sleep -Seconds 5
  }

  # Ask a live /btw Side Question + create a live Chat conversation + spawn an Adaptive Specialist Worker so Light-Mode screenshots showcase all features!
  Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/tasks/$($task.id)/side-questions" -Headers $hdr -ContentType "application/json" -Body '{"question":"Summarize submitted vs pending applications and top matched roles so far."}' | Out-Null
  Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/tasks/$($task.id)/spawn-worker" -Headers $hdr -ContentType "application/json" -Body '{"name":"Adaptive DACH Synonym Scout","strategy":"keyword_synonym_expansion","instruction":"Expand adjacent security role titles across DACH portals."}' | Out-Null
  $conv = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/chat/conversations" -Headers $hdr -ContentType "application/json" -Body '{"title":"DACH Cybersecurity Strategy Review","agent_key":"main_brain"}'
  Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9387/api/chat/conversations/$($conv.id)/messages" -Headers $hdr -ContentType "application/json" -Body '{"content":"Summarize our discovered vacancies, verified application receipts, and next adaptive strategy."}' | Out-Null

  # Capture genuine Playwright UI screenshots across all views!
  $env:JOBTEX_BASE_URL = "http://127.0.0.1:9387"
  $env:JOBTEX_DEMO_TOKEN = $tok
  Set-Location $root
  node scripts/capture_screenshots.mjs
  Write-Host "[demo] ALL REAL SCREENSHOTS CAPTURED SUCCESSFULLY!"
} finally {
  foreach ($p in $procs) {
    if ($p -and -not $p.HasExited) {
      Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
    }
  }
  # Also clean up any child node/postgres spawned inside demoDir
  Get-Process -Name "node","jobtex" -ErrorAction SilentlyContinue | Where-Object { $_.StartTime -gt (Get-Date).AddMinutes(-5) } | Stop-Process -Force -ErrorAction SilentlyContinue
}
