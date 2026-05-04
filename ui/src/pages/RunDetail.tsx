import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { ArrowLeft, Clock } from 'lucide-react';
import LiveLogs from '../components/LiveLogs';
import FailureReport from '../components/FailureReport';

interface RunDetailData {
  run: {
    id: string;
    job_id: string;
    status: string;
    created_at: string;
  };
  failure_report?: {
    plain_summary: string;
    technical_summary: string;
    error_type?: string;
  };
}

export default function RunDetail() {
  const { id } = useParams();
  const [data, setData] = useState<RunDetailData | null>(null);

  useEffect(() => {
    // Poll for status updates if running or pending
    let interval: ReturnType<typeof setInterval>;

    const fetchRun = () => {
      fetch(`/api/v1/runs/${id}`)
        .then(r => {
          if (!r.ok) throw new Error("HTTP error " + r.status);
          return r.json();
        })
        .then((res: RunDetailData) => {
          if (res && res.run) {
            setData(res);
            if (res.run.status === 'succeeded' || res.run.status === 'failed') {
              clearInterval(interval);
            }
          }
        })
        .catch(err => {
          console.error("Failed to fetch run:", err);
          clearInterval(interval);
        });
    };

    fetchRun();
    interval = setInterval(fetchRun, 2000);

    return () => clearInterval(interval);
  }, [id]);

  if (!data) return <div className="text-muted">Loading run...</div>;

  const isLive = data.run.status === 'running' || data.run.status === 'pending';

  return (
    <div>
      <Link to={`/jobs/${data.run.job_id}`} className="text-muted flex-gap" style={{ fontSize: '0.875rem', marginBottom: '2rem', display: 'inline-flex' }}>
        <ArrowLeft size={16} /> Back to Job
      </Link>

      <div className="flex-between mb-1">
        <div>
          <div className="flex-gap" style={{ marginBottom: '0.5rem' }}>
            <h1 style={{ margin: 0 }}>Run {data.run.id.split('-')[0]}</h1>
            <span className={`badge badge-${data.run.status}`}>{data.run.status}</span>
            {isLive && <span className="live-indicator"></span>}
          </div>
          <div className="text-muted flex-gap" style={{ fontSize: '0.875rem' }}>
            <Clock size={14} />
            Started: {new Date(data.run.created_at).toLocaleString()}
          </div>
        </div>
      </div>

      {data.run.status === 'failed' && data.failure_report && (
        <FailureReport report={data.failure_report} />
      )}

      <div className="card mt-2" style={{ padding: '0.5rem' }}>
        <div style={{ padding: '1rem', borderBottom: 'var(--glass-border)', display: 'flex', justifyContent: 'space-between' }}>
          <h3 style={{ margin: 0, fontSize: '1rem' }}>Execution Logs</h3>
          {isLive && <span style={{ fontSize: '0.875rem', color: 'var(--success)' }}>Streaming...</span>}
        </div>
        <LiveLogs runId={id!} />
      </div>
    </div>
  );
}
