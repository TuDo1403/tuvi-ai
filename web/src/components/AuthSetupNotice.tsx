export function AuthSetupNotice() {
  return (
    <main className="auth-page">
      <section className="auth-setup-panel">
        <p className="auth-setup-label">Authentication</p>
        <h1>Configure Clerk to enable profiles</h1>
        <p>
          Add Clerk keys to the web environment, then restart the Next.js
          server.
        </p>
      </section>
    </main>
  );
}

