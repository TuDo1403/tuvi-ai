import { SignUp } from "@clerk/nextjs";

import { AuthSetupNotice } from "@/components/AuthSetupNotice";
import { isClerkConfigured } from "@/lib/clerk-config";

export default function SignUpPage() {
  if (!isClerkConfigured) return <AuthSetupNotice />;

  return (
    <main className="auth-page">
      <SignUp signInUrl="/sign-in" fallbackRedirectUrl="/" />
    </main>
  );
}

