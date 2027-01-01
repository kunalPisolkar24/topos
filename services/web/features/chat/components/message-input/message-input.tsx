"use client"

import { MAX_TEXT_LENGTH } from "@/features/chat/constants"
import { useMessageInput } from "@/features/chat/hooks/message-input/use-message-input"

import { ACCEPTED_FILE_TYPES, INPUT_PLACEHOLDER } from "./constants"
import { AttachmentButton } from "./attachment-button"
import { CancelButton } from "./cancel-button"
import type { MessageInputProps } from "./interfaces"
import { ModelToggleButton } from "./model-toggle-button"
import { SubmitButton } from "./submit-button"

export function MessageInput({ onSubmit, isAnalyzing = false, onCancel }: MessageInputProps) {
  const {
    value,
    canSubmit,
    canUseFlare,
    isFlareSelected,
    toggleFlare,
    textareaRef,
    fileInputRef,
    isExtracting,
    extractionError,
    openFilePicker,
    handleFileChange,
    handleChange,
    handleKeyDown,
    handleSubmit,
  } = useMessageInput({ onSubmit, isAnalyzing })

  return (
    <div className="rounded-3xl border border-border bg-card shadow-sm">
      <textarea
        ref={textareaRef}
        value={value}
        onChange={handleChange}
        onKeyDown={handleKeyDown}
        placeholder={INPUT_PLACEHOLDER}
        maxLength={MAX_TEXT_LENGTH}
        rows={2}
        aria-label="Text to analyze"
        className="scrollbar-subtle max-h-40 w-full resize-none overflow-y-auto bg-transparent px-5 pt-4 pb-2 text-base text-foreground outline-none placeholder:text-muted-foreground md:text-sm"
      />
      <div className="flex items-center justify-between px-3 pb-3">
        <div className="flex items-center gap-2">
          <AttachmentButton
            isExtracting={isExtracting}
            disabled={isExtracting}
            onClick={openFilePicker}
          />
          {canUseFlare && (
            <ModelToggleButton isFlareSelected={isFlareSelected} onToggle={toggleFlare} />
          )}
        </div>
        {isAnalyzing && onCancel ? (
          <CancelButton onClick={onCancel} />
        ) : (
          <SubmitButton disabled={!canSubmit} onClick={handleSubmit} />
        )}
      </div>
      <input
        ref={fileInputRef}
        type="file"
        accept={ACCEPTED_FILE_TYPES}
        onChange={handleFileChange}
        className="hidden"
        aria-label="Upload document"
      />
      {extractionError && (
        <p role="alert" className="px-5 pb-4 text-sm text-destructive">
          {extractionError}
        </p>
      )}
    </div>
  )
}
