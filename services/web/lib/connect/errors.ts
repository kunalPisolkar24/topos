export class ConnectError extends Error {
  constructor(
    readonly code: string,
    message: string,
    readonly status: number,
    readonly oauthError?: string,
  ) {
    super(message)
    this.name = "ConnectError"
  }
}
