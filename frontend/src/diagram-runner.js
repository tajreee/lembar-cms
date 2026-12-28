// Runs in an opaque-origin sandbox. Only static SVG images leave this frame.
window.mermaid.initialize({
  startOnLoad: false,
  securityLevel: 'strict',
  suppressErrorRendering: true,
  htmlLabels: false,
  flowchart: { htmlLabels: false, useMaxWidth: false, nodeSpacing: 20, rankSpacing: 32, padding: 10 },
  er: { useMaxWidth: false },
  theme: 'base',
  themeVariables: { primaryColor: '#eaf0e5', primaryTextColor: '#19372e', primaryBorderColor: '#b7c4b7', lineColor: '#124e3d', fontFamily: 'Arial, sans-serif', fontSize: '14px' },
})

window.addEventListener('message', async event => {
  if (event.source !== parent || !Array.isArray(event.data?.diagrams)) return
  for (const [slot, source] of event.data.diagrams.entries()) {
    try {
      await window.mermaid.parse(source)
      const { svg } = await window.mermaid.render(`diagram-${slot}`, source)
      parent.postMessage({ slot, svg }, '*')
    } catch {
      // The parent already displays the original fenced source.
    }
  }
  parent.postMessage({ finished: true }, '*')
}, { once: true })
parent.postMessage({ ready: true }, '*')
