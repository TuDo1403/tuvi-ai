import { UserProfile } from "@clerk/nextjs";

import { AuthSetupNotice } from "@/components/AuthSetupNotice";
import { isClerkConfigured } from "@/lib/clerk-config";

export default function UserProfilePage() {
  if (!isClerkConfigured) return <AuthSetupNotice />;

  return (
    <main className="auth-page">
      <UserProfile routing="path" path="/user-profile" />
    </main>
  );
}

