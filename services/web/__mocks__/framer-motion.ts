import { createElement, Fragment, type ComponentType, type ReactNode } from "react"

export interface FramerMockState {
  inView: boolean
  reducedMotion: boolean
  motionProps: Array<Record<string, unknown>>
  motionDivProps: Array<Record<string, unknown>>
  asideProps: Array<Record<string, unknown>>
  lazyProps: Record<string, unknown> | null
  scrollCallback: ((latest: number) => void) | null
}

export const framerMockState: FramerMockState = {
  inView: true,
  reducedMotion: false,
  motionProps: [],
  motionDivProps: [],
  asideProps: [],
  lazyProps: null,
  scrollCallback: null,
}

declare module "framer-motion" {
  export const framerMockState: FramerMockState
}

const MOTION_PROPS = new Set(["initial", "animate", "whileInView", "viewport", "transition", "layoutId"])

function stripMotionProps(props: Record<string, unknown>) {
  const rest: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(props)) {
    if (!MOTION_PROPS.has(key)) rest[key] = value
  }
  return rest
}

const tagCache = new Map<string, ComponentType<Record<string, unknown>>>()

function makeTag(tag: string) {
  const cached = tagCache.get(tag)
  if (cached) return cached
  function MotionTag(props: Record<string, unknown>) {
    framerMockState.motionProps.push(props)
    if (tag === "div") framerMockState.motionDivProps.push(props)
    if (tag === "aside") framerMockState.asideProps.push(props)
    return createElement(tag, stripMotionProps(props), props.children as ReactNode)
  }
  MotionTag.displayName = `MotionTag(${tag})`
  tagCache.set(tag, MotionTag)
  return MotionTag
}

export const m = new Proxy(
  {},
  {
    get: (_target, tag) => (typeof tag === "string" ? makeTag(tag) : undefined),
  },
)

export function useReducedMotion() {
  return framerMockState.reducedMotion
}

export function useInView() {
  return framerMockState.inView
}

export function useScroll() {
  return { scrollY: { description: "fake-scroll-y" } }
}

export function useMotionValueEvent(
  _value: unknown,
  _event: string,
  cb: (latest: number) => void,
) {
  framerMockState.scrollCallback = cb
}

export function LazyMotion(props: Record<string, unknown>) {
  framerMockState.lazyProps = props
  return createElement(Fragment, null, props.children as ReactNode)
}

export const domMax = {}
export const domAnimation = { name: "domAnimation-stub" }
