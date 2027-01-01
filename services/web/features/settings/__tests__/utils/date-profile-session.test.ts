import { describe, expect, it } from "vitest"

import type { UserSession } from "@/features/settings/interfaces"
import type { UsersServiceUser } from "@/lib/users/types"
import {
  endOfDayExclusiveISO,
  formatDateKeyLabel,
  fromDateKey,
  startOfDayISO,
  toDateKey,
} from "@/features/settings/utils/date-key"
import { formatDate, formatDateTime, formatShortDate } from "@/features/settings/utils/format-date"
import { initialsFor } from "@/features/settings/utils/profile/initials-for"
import { toProfileView } from "@/features/settings/utils/profile/to-profile-view"
import { deviceLabel } from "@/features/settings/utils/sessions/device-label"
import { locationLabel } from "@/features/settings/utils/sessions/location-label"
import { toUserSession } from "@/features/settings/utils/sessions/to-user-session"

describe("date keys", () => {
  it("round-trips local dates", () => {
    const key = toDateKey(new Date(2030, 0, 5))
    expect(key).toBe("2030-01-05")
    const parsed = fromDateKey(key)
    expect(parsed).toBeInstanceOf(Date)
    expect(toDateKey(parsed as Date)).toBe(key)
  })

  it.each(["", "abc", "2030--01", "0-1-1", "2030-00-10"])("rejects %j", (key) => {
    expect(fromDateKey(key)).toBeUndefined()
  })

  it("builds day bounds", () => {
    expect(startOfDayISO("2030-01-05")).toBe("2030-01-05T00:00:00.000Z")
    expect(endOfDayExclusiveISO("2030-01-05")).toBe("2030-01-06T00:00:00.000Z")
    expect(endOfDayExclusiveISO("2030-12-31")).toBe("2031-01-01T00:00:00.000Z")
  })

  it("labels date keys", () => {
    expect(formatDateKeyLabel(new Date(2030, 0, 5))).toBe("Jan 5, 2030")
  })
})

describe("formatDate / formatShortDate / formatDateTime", () => {
  const iso = "2030-01-15T12:00:00.000Z"

  it("formats valid dates", () => {
    expect(formatDate(iso)).toBe("January 15, 2030")
    expect(formatShortDate(iso)).toBe("Jan 15, 2030")
    expect(formatDateTime(iso)).toMatch(/^Jan 15, /)
  })

  it.each([null, undefined, "", "not-a-date"])("returns null for %j", (value) => {
    expect(formatDate(value)).toBeNull()
    expect(formatShortDate(value)).toBeNull()
    expect(formatDateTime(value)).toBeNull()
  })
})

describe("initialsFor", () => {
  it("takes up to two uppercased initials", () => {
    expect(initialsFor("ada lovelace")).toBe("AL")
    expect(initialsFor("ada maria lovelace")).toBe("AM")
    expect(initialsFor("ada")).toBe("A")
    expect(initialsFor("  ada   lovelace ")).toBe("AL")
  })

  it("falls back to U for empty names", () => {
    expect(initialsFor("")).toBe("U")
    expect(initialsFor("   ")).toBe("U")
  })
})

describe("toProfileView", () => {
  const user: UsersServiceUser = {
    id: "u1",
    email: "ada@example.com",
    name: "Ada Lovelace",
    firstName: "Ada",
    lastName: "Lovelace",
    image: "img",
    createdAt: "2030-01-01",
    emailVerified: true,
  }

  it("maps a full user", () => {
    expect(toProfileView(user)).toEqual({
      id: "u1",
      name: "Ada Lovelace",
      firstName: "Ada",
      lastName: "Lovelace",
      email: "ada@example.com",
      image: "img",
      createdAt: "2030-01-01",
      emailVerified: true,
    })
  })

  it("derives the name and defaults missing fields", () => {
    const minimal = toProfileView({ id: "u2", email: "b@x.com", firstName: "Bo", lastName: "Li" })
    expect(minimal).toEqual({
      id: "u2",
      name: "Bo Li",
      firstName: "Bo",
      lastName: "Li",
      email: "b@x.com",
      image: null,
      createdAt: null,
      emailVerified: false,
    })
    expect(toProfileView({ id: "u3", email: "c@x.com" }).name).toBe("c@x.com")
    expect(toProfileView({ id: "u3", email: "c@x.com", name: "  " }).firstName).toBe("")
  })
})

function session(overrides: Partial<UserSession> = {}): UserSession {
  return {
    id: "s1",
    createdAt: null,
    lastSeenAt: null,
    expiresAt: null,
    ipAddress: "",
    browser: "",
    browserVersion: "",
    os: "",
    deviceType: "",
    countryCode: "",
    city: "",
    current: false,
    ...overrides,
  }
}

describe("deviceLabel", () => {
  it("joins capitalized device type, OS and browser", () => {
    expect(deviceLabel(session({ deviceType: "mobile", os: "iOS", browser: "Safari" }))).toBe(
      "Mobile · iOS · Safari",
    )
    expect(deviceLabel(session({ os: "Linux" }))).toBe("Linux")
  })

  it("falls back to Unknown device", () => {
    expect(deviceLabel(session())).toBe("Unknown device")
  })
})

describe("locationLabel", () => {
  it("joins place and IP", () => {
    expect(locationLabel(session({ city: "Pune", countryCode: "IN", ipAddress: "1.2.3.4" }))).toBe(
      "Pune, IN · 1.2.3.4",
    )
    expect(locationLabel(session({ ipAddress: "1.2.3.4" }))).toBe("1.2.3.4")
    expect(locationLabel(session({ city: "Pune" }))).toBe("Pune")
    expect(locationLabel(session())).toBe("")
  })

  it("normalizes loopback and IPv4-mapped addresses", () => {
    expect(locationLabel(session({ ipAddress: "::1" }))).toBe("127.0.0.1")
    expect(locationLabel(session({ ipAddress: "::ffff:10.0.0.9" }))).toBe("10.0.0.9")
    expect(locationLabel(session({ ipAddress: "::ffff:abcd" }))).toBe("::ffff:abcd")
  })
})

describe("toUserSession", () => {
  it("defaults absent wire fields", () => {
    expect(toUserSession({ id: "s1" })).toEqual({
      id: "s1",
      createdAt: null,
      lastSeenAt: null,
      expiresAt: null,
      ipAddress: "",
      browser: "",
      browserVersion: "",
      os: "",
      deviceType: "",
      countryCode: "",
      city: "",
      current: false,
    })
  })

  it("passes present fields through", () => {
    expect(
      toUserSession({ id: "s2", ipAddress: "1.1.1.1", current: true, city: "Pune" }),
    ).toMatchObject({ id: "s2", ipAddress: "1.1.1.1", current: true, city: "Pune" })
  })
})
