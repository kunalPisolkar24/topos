export class UsersServiceError extends Error {
  constructor(
    readonly code: string,
    message: string,
    readonly oauthError?: string,
  ) {
    super(message)
    this.name = "UsersServiceError"
  }
}
