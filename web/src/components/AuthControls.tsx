"use client";

import {
  SignInButton,
  SignUpButton,
  Show,
  UserButton,
} from "@clerk/nextjs";
import Link from "next/link";

export function AuthControls({ enabled }: { enabled: boolean }) {
  if (!enabled) {
    return (
      <div className="auth-controls" aria-label="Authentication setup">
        <span className="auth-status">Clerk not configured</span>
      </div>
    );
  }

  return (
    <div className="auth-controls" aria-label="User account">
      <Show when="signed-out">
        <SignInButton mode="modal">
          <button className="auth-button" type="button">
            Sign in
          </button>
        </SignInButton>
        <SignUpButton mode="modal">
          <button className="auth-button primary" type="button">
            Create profile
          </button>
        </SignUpButton>
      </Show>
      <Show when="signed-in">
        <Link className="auth-profile-link" href="/user-profile">
          Profile
        </Link>
        <UserButton />
      </Show>
    </div>
  );
}
