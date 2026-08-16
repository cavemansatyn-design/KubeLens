const insecureExample = `apiVersion: v1
kind: Pod
metadata:
  name: payment-api
  namespace: production
spec:
  containers:
    - name: payment-api
      image: payment-api:latest
      ports:
        - containerPort: 8080
      livenessProbe:
        httpGet:
          path: /healthz
          port: 8080
        initialDelaySeconds: 10
        periodSeconds: 10
      resources:
        requests:
          cpu: 100m
          memory: 128Mi
`;

const secureExample = `apiVersion: v1
kind: Pod
metadata:
  name: secure-api
  namespace: production
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: api
      image: ghcr.io/example/api:1.2.3
      ports:
        - containerPort: 8080
      readinessProbe:
        httpGet:
          path: /ready
          port: 8080
      livenessProbe:
        httpGet:
          path: /healthz
          port: 8080
      securityContext:
        allowPrivilegeEscalation: false
        capabilities:
          drop: [ALL]
      resources:
        requests:
          cpu: 100m
          memory: 128Mi
        limits:
          cpu: 500m
          memory: 512Mi
`;

const policyExample = `apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: basic-pod-policy
spec:
  checks:
    - name: no-host-network
      expression: '!(has(object.spec.hostNetwork) && object.spec.hostNetwork == true)'
      severity: error
      message: Pods must not use host networking.
    - name: non-root
      expression: has(object.spec.securityContext) && object.spec.securityContext.runAsNonRoot == true
      severity: error
      message: Pod must set spec.securityContext.runAsNonRoot=true.
    - name: container-count
      expression: object.spec.containers.size() <= 5
      severity: warning
      message: Pods should contain no more than five containers.
`;

const els = {
  manifest: document.getElementById('manifest'),
  policy: document.getElementById('policy'),
  includePolicy: document.getElementById('include-policy'),
  analyzeBtn: document.getElementById('analyze-btn'),
  loadInsecure: document.getElementById('load-insecure'),
  loadSecure: document.getElementById('load-secure'),
  emptyState: document.getElementById('empty-state'),
  results: document.getElementById('results'),
  summaryGrid: document.getElementById('summary-grid'),
  resourceCard: document.getElementById('resource-card'),
  checks: document.getElementById('checks'),
  errorBox: document.getElementById('error-box'),
  statusPill: document.getElementById('status-pill'),
  filters: document.querySelectorAll('.filter'),
};

let currentReport = null;
let activeFilter = 'all';

function init() {
  els.manifest.value = insecureExample;
  els.policy.value = policyExample;
  els.loadInsecure.addEventListener('click', () => {
    els.manifest.value = insecureExample;
    els.policy.value = policyExample;
    els.includePolicy.checked = true;
  });
  els.loadSecure.addEventListener('click', () => {
    els.manifest.value = secureExample;
    els.includePolicy.checked = false;
  });
  els.analyzeBtn.addEventListener('click', analyze);
  els.filters.forEach((btn) => btn.addEventListener('click', () => setFilter(btn.dataset.filter)));
}

async function analyze() {
  els.errorBox.classList.add('hidden');
  els.analyzeBtn.disabled = true;
  els.analyzeBtn.textContent = 'Analyzing…';
  els.statusPill.textContent = 'Running analysis';
  els.statusPill.className = 'status-pill';

  const payload = {
    manifest: els.manifest.value,
    policy: els.includePolicy.checked ? els.policy.value : '',
  };

  try {
    const res = await fetch('/api/analyze', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    const data = await res.json();
    if (!res.ok || data.error) {
      throw new Error(data.error || 'Analysis failed');
    }
    renderReport(data.report);
  } catch (err) {
    els.errorBox.textContent = err.message;
    els.errorBox.classList.remove('hidden');
    els.statusPill.textContent = 'Error';
    els.statusPill.className = 'status-pill fail';
  } finally {
    els.analyzeBtn.disabled = false;
    els.analyzeBtn.textContent = 'Analyze Pod';
  }
}

function renderReport(report) {
  currentReport = report;
  els.emptyState.classList.add('hidden');
  els.results.classList.remove('hidden');

  const s = report.summary;
  els.summaryGrid.innerHTML = `
    <div class="summary-card"><strong>${s.total}</strong><span>Total checks</span></div>
    <div class="summary-card"><strong>${s.passed}</strong><span>Passed</span></div>
    <div class="summary-card"><strong>${s.warnings}</strong><span>Warnings</span></div>
    <div class="summary-card"><strong>${s.failed + s.errors}</strong><span>Failed</span></div>
  `;

  els.resourceCard.innerHTML = `
    <dl>
      <div><dt>Pod</dt><dd>${escapeHtml(report.resource.name)}</dd></div>
      <div><dt>Namespace</dt><dd>${escapeHtml(report.resource.namespace)}</dd></div>
      <div><dt>Containers</dt><dd>${report.resource.containers || 0}</dd></div>
    </dl>
  `;

  if (s.failed > 0 || s.errors > 0) {
    els.statusPill.textContent = 'Issues found';
    els.statusPill.className = 'status-pill fail';
  } else if (s.warnings > 0) {
    els.statusPill.textContent = 'Warnings only';
    els.statusPill.className = 'status-pill warn';
  } else {
    els.statusPill.textContent = 'All checks passed';
    els.statusPill.className = 'status-pill pass';
  }

  renderChecks();
}

function setFilter(filter) {
  activeFilter = filter;
  els.filters.forEach((btn) => btn.classList.toggle('active', btn.dataset.filter === filter));
  renderChecks();
}

function renderChecks() {
  if (!currentReport) return;
  const items = currentReport.checks.filter((check) => activeFilter === 'all' || check.category === activeFilter);
  els.checks.innerHTML = items.map(renderCheck).join('');
}

function renderCheck(check) {
  const status = check.status || 'pass';
  const message = check.message || check.name;
  const rec = check.recommendation ? `<p class="check-rec">${escapeHtml(check.recommendation)}</p>` : '';
  return `
    <article class="check-card ${status}">
      <div class="check-head">
        <h3>${escapeHtml(check.name)}</h3>
        <span class="badge ${status}">${status}</span>
      </div>
      <p class="check-meta">${escapeHtml(check.category)} · ${escapeHtml(check.id)}</p>
      <p>${escapeHtml(message)}</p>
      ${rec}
    </article>
  `;
}

function escapeHtml(value) {
  return String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');
}

init();
