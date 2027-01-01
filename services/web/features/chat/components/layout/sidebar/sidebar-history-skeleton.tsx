import { Skeleton } from "@/components/ui/skeleton"

export function SidebarHistorySkeleton() {
  return (
    <>
      <p role="status" className="sr-only">
        Loading chats...
      </p>
      <ul aria-hidden="true" className="flex flex-col gap-0.5">
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-40 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-28 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-36 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-24 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-44 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-32 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-40 max-w-full" />
        </li>
        <li className="flex h-8 items-center px-3">
          <Skeleton className="h-4 w-24 max-w-full" />
        </li>
      </ul>
    </>
  )
}
