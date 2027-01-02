export const AUTH_COPY = {
  login: {
    label: "Sign In",
    title: "Welcome Back",
    backHref: "/signup",
    backLabel: "Don't have an account? Sign up here.",
    submit: "Sign in",
    submitting: "Signing in...",
  },
  signup: {
    label: "Create Account",
    title: "Get Started",
    backHref: "/login",
    backLabel: "Already have an account? Login here.",
    submit: "Create account",
    submitting: "Creating account...",
  },
  social: {
    divider: "Or continue with",
    google: "Continue with Google",
    github: "Continue with GitHub",
  },
  fields: {
    firstName: { label: "First Name", placeholder: "John" },
    lastName: { label: "Last Name", placeholder: "Doe" },
    email: { label: "Email", placeholder: "you@example.com" },
    username: {
      label: "Username",
      placeholder: "ada_lovelace",
      hint: "3–30 characters: lowercase letters, numbers, or underscores",
    },
    password: { label: "Password", placeholder: "••••••••" },
    confirmPassword: { label: "Confirm Password", placeholder: "••••••••" },
  },
  turnstile: {
    config: "Human verification is unavailable right now.",
    expired: "Verification expired. Retry to continue.",
    timeout: "Verification timed out. Retry to continue.",
    unsupported: "Your browser could not load human verification.",
    fallback: "Verification failed. Retry to continue.",
    pending: "Complete verification to continue.",
    retry: "Retry verification",
  },
} as const
