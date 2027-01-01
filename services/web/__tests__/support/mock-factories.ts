import { cloneElement, createElement, Fragment, isValidElement, type ReactNode } from "react"

const STRIPPED_PROPS = new Set(["showCloseButton", "showSwipeHandle"])

export function passthroughFactory() {
  return (tag: string) => {
    function Passthrough(props: Record<string, unknown>) {
      const { children, ...rest } = props
      const domProps: Record<string, unknown> = {}
      for (const [key, value] of Object.entries(rest)) {
        if (!key.startsWith("render") && !STRIPPED_PROPS.has(key)) domProps[key] = value
      }
      return createElement(tag, domProps, children as ReactNode)
    }
    Passthrough.displayName = `Passthrough(${tag})`
    return Passthrough
  }
}

export function renderChildMock(props: Record<string, unknown>) {
  return createElement(Fragment, null, props.render as ReactNode)
}

export function drawerCloseMock(props: Record<string, unknown>) {
  const rendered = props.render as ReactNode
  if (isValidElement(rendered)) {
    return cloneElement(rendered, {}, props.children as ReactNode)
  }
  return createElement("button", null, props.children as ReactNode)
}
