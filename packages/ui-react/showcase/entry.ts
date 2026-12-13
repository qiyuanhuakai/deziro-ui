// Keep the opt-in desktop styles in the migration gallery out of the portable catalog.
const params = new URLSearchParams(location.search);
if (["fixture", "theme", "mode", "state"].some(key => params.has(key))) {
  void import("./main");
} else {
  void import("./catalog");
}
