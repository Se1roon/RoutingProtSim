import type { Issue } from '../model/topology'

export interface Notice {
  kind: 'info' | 'warning' | 'error'
  text: string
  issues?: Issue[]
}

function describeIssue(issue: Issue): string {
  if (issue.linkId) return `Link ${issue.linkId}: ${issue.message}`
  if (issue.routerId) return `Router ${issue.routerId}: ${issue.message}`
  return issue.message
}

interface NoticeBannerProps {
  notice: Notice
  onClose: () => void
}

export function NoticeBanner({ notice, onClose }: NoticeBannerProps) {
  return (
    <div className={`notice notice--${notice.kind}`} role={notice.kind === 'error' ? 'alert' : 'status'}>
      <div className="notice__body">
        <p className="notice__text">{notice.text}</p>
        {notice.issues && notice.issues.length > 0 && (
          <ul className="notice__issues">
            {notice.issues.map((issue, i) => (
              <li key={i}>{describeIssue(issue)}</li>
            ))}
          </ul>
        )}
      </div>
      <button type="button" className="notice__close" aria-label="Close" onClick={onClose}>
        ×
      </button>
    </div>
  )
}
