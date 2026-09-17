export const clerkPublishableKey =
  process.env.NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY ?? "";

export const clerkSecretKey = process.env.CLERK_SECRET_KEY ?? "";

const clerkEnabled = process.env.NEXT_PUBLIC_CLERK_ENABLED !== "false";

export const isClerkConfigured = Boolean(
  clerkEnabled && clerkPublishableKey && clerkSecretKey,
);
