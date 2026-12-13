// Starters install their own published packages. Only scan the repository
// showcase when starting Vite from this workspace.
export default {
  optimizeDeps: { entries: ["packages/ui-react/showcase/index.html"] },
};
