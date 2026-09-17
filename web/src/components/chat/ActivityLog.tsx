"use client";

export function ActivityLog({ steps, open }: { steps: string[]; open: boolean }) {
  if (!open || steps.length === 0) return null;
  return (
    <ul className="activity-log">
      {steps.map((step, i) => {
        const last = i === steps.length - 1;
        return (
          <li key={i} className={`activity-step${last ? " current" : " done"}`}>
            <span className="activity-dot" aria-hidden="true" />
            <span>{step}</span>
          </li>
        );
      })}
    </ul>
  );
}
