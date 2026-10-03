import { FileUp } from 'lucide-react'
import { useDropzone } from 'react-dropzone'

import { cn } from '@/lib/cn'

/** Drop a PDF here or click to choose one. Rejections are reported through onReject. */
export function Dropzone({
  onFile,
  onReject,
  maxBytes,
  disabled,
  title = 'Drop your resume here',
  hint,
}: {
  onFile: (f: File) => void
  onReject: (message: string) => void
  maxBytes: number
  disabled?: boolean
  title?: string
  hint?: string
}) {
  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    accept: { 'application/pdf': ['.pdf'] },
    maxFiles: 1,
    maxSize: maxBytes,
    disabled,
    onDropAccepted: (files) => files[0] && onFile(files[0]),
    onDropRejected: (rejections) => {
      const code = rejections[0]?.errors[0]?.code
      onReject(
        code === 'file-too-large'
          ? `The file is larger than ${Math.round(maxBytes / 1024 / 1024)} MB. Export a smaller PDF.`
          : code === 'file-invalid-type'
            ? 'Only PDF files are accepted.'
            : 'Drop one PDF file.',
      )
    },
  })

  return (
    <div
      {...getRootProps()}
      className={cn(
        'group flex cursor-pointer flex-col items-center gap-3 rounded-panel border border-dashed border-line-strong bg-surface px-6 py-10 text-center transition-colors hover:border-accent/60 hover:bg-accent-soft/40',
        isDragActive && 'border-accent bg-accent-soft/60',
        disabled && 'pointer-events-none opacity-60',
      )}
    >
      <input {...getInputProps()} aria-label="Choose a PDF file" />
      <div className="grid size-12 place-items-center rounded-2xl border border-line bg-raised text-accent transition-transform group-hover:-translate-y-0.5">
        <FileUp className="size-5" aria-hidden />
      </div>
      <div className="flex flex-col gap-1">
        <p className="font-display text-lg font-semibold">{isDragActive ? 'Drop to upload' : title}</p>
        <p className="text-sm text-muted">{hint ?? 'or click to choose a PDF'}</p>
      </div>
    </div>
  )
}
