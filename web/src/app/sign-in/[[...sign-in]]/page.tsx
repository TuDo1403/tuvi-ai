import { SignIn } from "@clerk/nextjs";

import { AuthSetupNotice } from "@/components/AuthSetupNotice";
import { isClerkConfigured } from "@/lib/clerk-config";

export default function SignInPage() {
  if (!isClerkConfigured) return <AuthSetupNotice />;

  return (
    <main className="auth-page">
      <SignIn signUpUrl="/sign-up" fallbackRedirectUrl="/" />
    </main>
  );
}

