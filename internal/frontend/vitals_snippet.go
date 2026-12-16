package frontend

func WebVitalsScript() string {
	return cdpVitalsInitScript
}

const cdpVitalsInitScript = `(() => {
  if (window.__extentVitals) return;
  const state = {
    ttfbMs: 0,
    fcpMs: 0,
    lcpMs: 0,
    inpMs: 0,
    cls: 0,
    tbtMs: 0,
    hydrationMs: 0,
    hydrationSource: "",
    longTaskCount: 0,
    interactionFallbackMs: 0
  };
  const observe = (type, cb, extra) => {
    try {
      const po = new PerformanceObserver((list) => {
        for (const entry of list.getEntries()) cb(entry);
      });
      po.observe(Object.assign({ type, buffered: true }, extra || {}));
    } catch {}
  };
  observe("paint", (entry) => {
    if (entry.name === "first-contentful-paint") {
      state.fcpMs = entry.startTime;
    }
  });
  observe("largest-contentful-paint", (entry) => {
    if (entry.startTime > state.lcpMs) {
      state.lcpMs = entry.startTime;
    }
  });
  observe("layout-shift", (entry) => {
    if (!entry.hadRecentInput) {
      state.cls += entry.value;
    }
  });
  observe("longtask", (entry) => {
    state.longTaskCount += 1;
    if (entry.duration > 50) {
      state.tbtMs += entry.duration - 50;
    }
  });
  observe("event", (entry) => {
    if (entry.interactionId > 0 || entry.name === "click" || entry.name === "pointerdown" || entry.name === "keydown") {
      if (entry.duration > state.inpMs) {
        state.inpMs = entry.duration;
      }
    }
  }, { durationThreshold: 16 });

  window.__extentStartInteractionProbe = () => {
    const start = performance.now();
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        const dur = performance.now() - start;
        if (dur > state.interactionFallbackMs) {
          state.interactionFallbackMs = dur;
        }
      });
    });
  };

  window.__extentReadVitals = () => {
    const nav = performance.getEntriesByType("navigation")[0];
    if (nav) {
      state.ttfbMs = Math.max(0, nav.responseStart - nav.startTime);
    }
    for (const markName of ["__extent_hydration_end", "sveltekit:start", "next-hydration", "react-hydration"]) {
      const marks = performance.getEntriesByName(markName);
      if (marks.length > 0) {
        state.hydrationMs = marks[marks.length - 1].startTime;
        state.hydrationSource = markName;
        break;
      }
    }
    if (state.hydrationMs <= 0 && nav && nav.domInteractive > 0) {
      state.hydrationMs = Math.max(0, nav.domInteractive - (state.fcpMs || nav.responseEnd));
      state.hydrationSource = "domInteractive";
    }
    if (state.inpMs <= 0 && state.interactionFallbackMs > 0) {
      state.inpMs = state.interactionFallbackMs;
    }
    return JSON.stringify(state);
  };
  window.__extentVitals = state;
})();`
