import { QueryClient } from "@tanstack/react-query"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { deleteChat } from "@/features/chat/services/chats/delete-chat"
import { getChatHistoryPage } from "@/features/chat/services/chats/get-chat-history"
import { listChats } from "@/features/chat/services/chats/list-chats"
import { renameChat } from "@/features/chat/services/chats/rename-chat"

const mocks = vi.hoisted(() => ({ fetchAuthedJson: vi.fn() }))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

describe("chat services", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    mocks.fetchAuthedJson.mockReset()
    queryClient = new QueryClient()
  })

  it("listChats requests with cursor and normalizes an empty nextCursor", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ chats: [{ id: "1" }], nextCursor: "" })
    await expect(listChats(queryClient, "cur sor")).resolves.toEqual({
      chats: [{ id: "1" }],
      nextCursor: undefined,
    })
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/chat?cursor=cur%20sor", queryClient)

    mocks.fetchAuthedJson.mockResolvedValue({ chats: [], nextCursor: "n" })
    await expect(listChats(queryClient)).resolves.toEqual({ chats: [], nextCursor: "n" })
    expect(mocks.fetchAuthedJson).toHaveBeenLastCalledWith("/api/chat", queryClient)
  })

  it("getChatHistoryPage encodes chat id and cursor", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ messages: [], nextCursor: "x" })
    await getChatHistoryPage(queryClient, "chat/1", "a&b")
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/chat/chat%2F1?cursor=a%26b", queryClient)

    await getChatHistoryPage(queryClient, "chat1")
    expect(mocks.fetchAuthedJson).toHaveBeenLastCalledWith("/api/chat/chat1", queryClient)
  })

  it("deleteChat issues a DELETE", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ ok: true })
    await expect(deleteChat(queryClient, "c1")).resolves.toBeUndefined()
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/chat/c1", queryClient, { method: "DELETE" })
  })

  it("renameChat PATCHes the title and unwraps the chat", async () => {
    const chat = { id: "c1", title: "New", updatedAt: null }
    mocks.fetchAuthedJson.mockResolvedValue({ chat })
    await expect(renameChat(queryClient, "c1", "New")).resolves.toBe(chat)
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/chat/c1", queryClient, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title: "New" }),
    })
  })
})
