import { getToken } from "next-auth/jwt"
import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { env } from "@/lib/config/env"

const PUBLIC_PAGES = new Set([
  "/",
  "/login",
  "/signup",
  "/about",
  "/contact",
  "/privacy",
  "/support",
  "/terms",
])

const PROTECTED_PAGES = new Set(["/chat", "/settings"])

export async function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl
  const token = await getToken({ req: request, secret: env.auth.secret })

  if (token) {
    if (PUBLIC_PAGES.has(pathname)) {
      return NextResponse.redirect(new URL("/chat", request.url))
    }
    return NextResponse.next()
  }

  if (PROTECTED_PAGES.has(pathname)) {
    const url = new URL("/login", request.url)
    url.searchParams.set("callbackUrl", pathname)
    return NextResponse.redirect(url)
  }

  return NextResponse.next()
}

export const config = {
  matcher: [
    "/",
    "/login",
    "/signup",
    "/about",
    "/contact",
    "/privacy",
    "/support",
    "/terms",
    "/chat",
    "/settings",
  ],
}
