package api

const recorderRootHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Google Recorder API Gateway — Diarization Engine</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      background: #04080c;
      color: #e2e8f0;
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      min-height: 100vh;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 24px;
    }
    .card {
      width: 100%;
      max-width: 720px;
      background: #090e17;
      border: 1px solid rgba(239, 68, 68, 0.25);
      border-radius: 16px;
      padding: 32px;
      box-shadow: 0 20px 40px rgba(0, 0, 0, 0.6), 0 0 40px rgba(239, 68, 68, 0.08);
    }
    .header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      border-bottom: 1px solid rgba(255, 255, 255, 0.08);
      padding-bottom: 16px;
      margin-bottom: 24px;
    }
    .title-group {
      display: flex;
      align-items: center;
      gap: 12px;
    }
    .icon {
      width: 36px;
      height: 36px;
      border-radius: 8px;
      background: rgba(239, 68, 68, 0.15);
      border: 1px solid rgba(239, 68, 68, 0.4);
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 18px;
    }
    h1 {
      font-size: 16px;
      font-weight: 700;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      color: #ffffff;
    }
    .sub {
      font-size: 11px;
      color: #94a3b8;
      margin-top: 2px;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 10px;
      border-radius: 9999px;
      font-size: 10px;
      font-weight: 600;
      letter-spacing: 0.05em;
      background: rgba(16, 185, 129, 0.15);
      color: #34d399;
      border: 1px solid rgba(16, 185, 129, 0.3);
    }
    .dot {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: #10b981;
      box-shadow: 0 0 8px #10b981;
    }
    .desc {
      font-size: 12px;
      color: #cbd5e1;
      line-height: 1.6;
      margin-bottom: 24px;
    }
    .cta-box {
      background: linear-gradient(135deg, rgba(239, 68, 68, 0.12), rgba(16, 185, 129, 0.08));
      border: 1px solid rgba(239, 68, 68, 0.4);
      border-radius: 12px;
      padding: 20px;
      margin-bottom: 24px;
      text-align: center;
    }
    .cta-text {
      font-size: 11px;
      color: #cbd5e1;
      margin-bottom: 12px;
    }
    .cta-btn {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 10px 20px;
      border-radius: 8px;
      background: #ef4444;
      color: #ffffff;
      text-decoration: none;
      font-size: 12px;
      font-weight: 700;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      transition: all 0.2s;
      box-shadow: 0 4px 14px rgba(239, 68, 68, 0.4);
    }
    .cta-btn:hover {
      background: #f87171;
      transform: translateY(-1px);
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(2, 1fr);
      gap: 12px;
      margin-bottom: 24px;
    }
    .stat {
      background: rgba(4, 8, 12, 0.7);
      border: 1px solid rgba(255, 255, 255, 0.06);
      border-radius: 8px;
      padding: 12px;
    }
    .stat-label {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: #64748b;
    }
    .stat-val {
      font-size: 13px;
      font-weight: 700;
      color: #f1f5f9;
      margin-top: 4px;
    }
    .endpoints {
      background: rgba(4, 8, 12, 0.5);
      border: 1px solid rgba(255, 255, 255, 0.06);
      border-radius: 8px;
      padding: 14px;
    }
    .ep-title {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: #64748b;
      margin-bottom: 8px;
    }
    .ep-list {
      list-style: none;
      display: flex;
      flex-direction: column;
      gap: 6px;
    }
    .ep-item {
      display: flex;
      align-items: center;
      justify-content: space-between;
      font-size: 11px;
    }
    .ep-item a {
      color: #f87171;
      text-decoration: none;
    }
    .ep-item a:hover {
      text-decoration: underline;
    }
    .method {
      color: #10b981;
      font-weight: 700;
      margin-right: 6px;
    }
    .footer {
      margin-top: 24px;
      text-align: center;
      font-size: 10px;
      color: #475569;
    }
  </style>
</head>
<body>
  <div class="card">
    <div class="header">
      <div class="title-group">
        <div class="icon">🎙️</div>
        <div>
          <h1>Google Recorder API Gateway</h1>
          <div class="sub">Headless Go Daemon &bull; Port 8091 &bull; echosh-labs</div>
        </div>
      </div>
      <div class="badge">
        <span class="dot"></span>
        <span>DAEMON OPERATIONAL</span>
      </div>
    </div>

    <p class="desc">
      This service runs natively in WSL2 as an autonomous bridge to the Google Recorder ecosystem, providing speaker diarization, audio snippet streaming, protobuf parsing, and continuous library synchronization.
    </p>

    <div class="cta-box">
      <div class="cta-text">
        All interactive Google Recorder playback, diarization visualizations, waveform analysis, and local search have been consolidated into the unified Sovereign Genesis Cockpit:
      </div>
      <a href="http://localhost:8082/recorder" class="cta-btn">
        <span>Launch Sovereign Cockpit (:8082)</span>
        <span>&rarr;</span>
      </a>
    </div>

    <div class="grid">
      <div class="stat">
        <div class="stat-label">Diarization Engine</div>
        <div class="stat-val">Google Protobuf Diarization</div>
      </div>
      <div class="stat">
        <div class="stat-label">Substrate Port</div>
        <div class="stat-val">8091 (WSL2 Ubuntu)</div>
      </div>
      <div class="stat">
        <div class="stat-label">Cache Store</div>
        <div class="stat-val">Local WAV / Audio Transcripts</div>
      </div>
      <div class="stat">
        <div class="stat-label">Model Context Protocol</div>
        <div class="stat-val">JSON-RPC 2.0 on /mcp</div>
      </div>
    </div>

    <div class="endpoints">
      <div class="ep-title">Programmable REST &amp; Diarization Endpoints</div>
      <ul class="ep-list">
        <li class="ep-item">
          <span><span class="method">GET</span><a href="/healthz">/healthz</a></span>
          <span style="color:#64748b;">Substrate Health &amp; Telemetry</span>
        </li>
        <li class="ep-item">
          <span><span class="method">GET</span><a href="/api/v1/auth/status">/api/v1/auth/status</a></span>
          <span style="color:#64748b;">Google Account Auth State</span>
        </li>
        <li class="ep-item">
          <span><span class="method">GET</span><a href="/api/v1/recordings">/api/v1/recordings</a></span>
          <span style="color:#64748b;">Diarized Recordings Catalog</span>
        </li>
        <li class="ep-item">
          <span><span class="method">POST</span><a href="/mcp">/mcp</a></span>
          <span style="color:#64748b;">Model Context Protocol (JSON-RPC)</span>
        </li>
      </ul>
    </div>

    <div class="footer">
      Justin Andrew Wood Sovereign Ecosystem &bull; Dual-Sanctum Privacy Doctrine In Effect
    </div>
  </div>
</body>
</html>`
