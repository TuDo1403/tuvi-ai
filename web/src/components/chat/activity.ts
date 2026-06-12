// Derives the single "current activity" phrase from the accumulated step log.
export function currentActivity(steps: string[]): string {
  return steps.length > 0 ? steps[steps.length - 1] : "";
}
