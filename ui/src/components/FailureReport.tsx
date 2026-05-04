import { useState } from 'react';
import { AlertCircle, ChevronDown, ChevronUp } from 'lucide-react';

interface FailureReportProps {
  report: {
    plain_summary: string;
    technical_summary: string;
    error_type?: string;
  };
}

export default function FailureReport({ report }: FailureReportProps) {
  const [expanded, setExpanded] = useState(false);

  return (
    <div className="alert alert-error mt-1">
      <div className="flex-gap" style={{ alignItems: 'flex-start' }}>
        <AlertCircle size={24} style={{ flexShrink: 0, marginTop: '2px' }} />
        <div style={{ flex: 1 }}>
          <h4 style={{ margin: 0, fontSize: '1.125rem', color: '#f87171' }}>
            {report.error_type || "Execution Failed"}
          </h4>
          <p style={{ marginTop: '0.5rem', color: '#fecaca', lineHeight: 1.5 }}>
            {report.plain_summary}
          </p>
        </div>
      </div>

      {report.technical_summary && (
        <div style={{ marginTop: '0.5rem' }}>
          <button 
            onClick={() => setExpanded(!expanded)}
            style={{ 
              background: 'transparent', 
              border: 'none', 
              color: '#fca5a5', 
              cursor: 'pointer',
              display: 'flex',
              alignItems: 'center',
              gap: '0.5rem',
              fontFamily: 'inherit',
              fontWeight: 600,
              padding: '0.5rem 0'
            }}
          >
            {expanded ? <ChevronUp size={16} /> : <ChevronDown size={16} />}
            {expanded ? "Hide Technical Details" : "View Technical Details"}
          </button>
          
          {expanded && (
            <div style={{
              background: 'rgba(0,0,0,0.3)',
              padding: '1rem',
              borderRadius: '8px',
              fontFamily: 'monospace',
              fontSize: '0.875rem',
              color: '#f87171',
              whiteSpace: 'pre-wrap',
              marginTop: '0.5rem',
              border: '1px solid rgba(239, 68, 68, 0.2)'
            }}>
              {report.technical_summary}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
