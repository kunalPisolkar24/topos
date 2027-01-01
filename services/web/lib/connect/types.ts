export type ConnectErrorPayload = {
  code?: string
  message?: string
}

export type ConnectClient = {
  call<T>(procedure: string, body: object, headers?: Record<string, string>): Promise<T>
  stream<T>(
    procedure: string,
    body: object,
    headers?: Record<string, string>,
    signal?: AbortSignal,
  ): AsyncGenerator<T>
}
