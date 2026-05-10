(function () {
  const HEURISTIC_DESC = {
    H1:
      "Manhattan distance to the next checkpoint digit (or to O when all digits are satisfied).",
    H2:
      "Sum of Manhattan distances along the chain of remaining digits, ending at O.",
    H3:
      "H2 multiplied by the smallest positive tile cost on walkable cells (weighted-cost intuition).",
    H4:
      "Chebyshev (L-infinity) distance to the next subgoal (next digit or O).",
    H5:
      "(NumPhases - phase) * MinPositiveCost: scales the number of remaining checkpoints by the minimum positive walkable tile cost.",
  };

  const puzzle = document.getElementById("puzzle");
  const file = document.getElementById("file");
  const algorithm = document.getElementById("algorithm");
  const heuristic = document.getElementById("heuristic");
  const heuristicDesc = document.getElementById("heuristic-desc");
  const solveBtn = document.getElementById("solve");
  const stats = document.getElementById("stats");
  const errorEl = document.getElementById("error");
  const playbackSection = document.getElementById("playback-section");
  const gridOut = document.getElementById("grid");
  const scrub = document.getElementById("scrub");
  const stepNum = document.getElementById("step-num");
  const stepMax = document.getElementById("step-max");
  const prevBtn = document.getElementById("prev");
  const nextBtn = document.getElementById("next");

  let frames = [];
  let step = 0;

  function syncHeuristicDisabled() {
    const ucs = algorithm.value === "UCS";
    heuristic.disabled = ucs;
    if (ucs) {
      heuristic.value = "";
    }
    updateHeuristicDescription();
  }

  function updateHeuristicDescription() {
    const ucs = algorithm.value === "UCS";
    if (ucs) {
      heuristicDesc.textContent =
        "UCS does not use a heuristic; search expands by path cost only.";
      heuristicDesc.classList.remove("hidden");
      return;
    }
    const key = heuristic.value;
    const text = key && HEURISTIC_DESC[key];
    if (!text) {
      heuristicDesc.textContent = "";
      heuristicDesc.classList.add("hidden");
      return;
    }
    heuristicDesc.textContent = key + ": " + text;
    heuristicDesc.classList.remove("hidden");
  }

  algorithm.addEventListener("change", syncHeuristicDisabled);
  heuristic.addEventListener("change", updateHeuristicDescription);
  syncHeuristicDisabled();

  file.addEventListener("change", function () {
    const f = file.files && file.files[0];
    if (!f) return;
    const r = new FileReader();
    r.onload = function () {
      puzzle.value = String(r.result || "");
    };
    r.readAsText(f);
    file.value = "";
  });

  function showError(msg) {
    if (!msg) {
      errorEl.classList.add("hidden");
      errorEl.textContent = "";
      return;
    }
    errorEl.classList.remove("hidden");
    errorEl.textContent = msg;
  }

  function renderFrame() {
    if (!frames.length) {
      gridOut.textContent = "";
      return;
    }
    const i = Math.max(0, Math.min(step, frames.length - 1));
    step = i;
    const lines = frames[i].lines || [];
    gridOut.textContent = lines.join("\n");
    stepNum.textContent = String(i);
    scrub.value = String(i);
  }

  function setFrames(newFrames) {
    frames = newFrames || [];
    step = 0;
    if (!frames.length) {
      playbackSection.classList.add("hidden");
      return;
    }
    playbackSection.classList.remove("hidden");
    const max = frames.length - 1;
    stepMax.textContent = String(max);
    scrub.min = "0";
    scrub.max = String(max);
    scrub.value = "0";
    renderFrame();
  }

  scrub.addEventListener("input", function () {
    step = parseInt(scrub.value, 10) || 0;
    renderFrame();
  });

  prevBtn.addEventListener("click", function () {
    step = Math.max(0, step - 1);
    renderFrame();
  });

  nextBtn.addEventListener("click", function () {
    step = Math.min(frames.length - 1, step + 1);
    renderFrame();
  });

  solveBtn.addEventListener("click", async function () {
    stats.textContent = "";
    showError("");
    setFrames([]);

    const body = {
      puzzleText: puzzle.value,
      algorithm: algorithm.value,
      heuristic: heuristic.disabled ? "" : heuristic.value,
    };

    try {
      const res = await fetch("/api/solve", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      const data = await res.json();
      if (!data.solvable) {
        showError(data.error || "No solution");
        return;
      }
      const lines = [
        "moves: " + (data.moves || ""),
        "totalCost: " + data.totalCost,
        "iterations: " + data.iterations,
        "elapsedMs: " + data.elapsedMs,
      ];
      stats.textContent = lines.join("\n");
      setFrames(data.frames || []);
    } catch (e) {
      showError(String(e && e.message ? e.message : e));
    }
  });
})();
