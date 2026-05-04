import { useEffect, useState } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import { Play, Terminal, Clock, ArrowLeft } from 'lucide-react';

interface Run {
  id: string;
  status: string;
  started_at: string;
  created_at: string;
}

interface JobDetail {
  job: {
    id: string;
    name: string;
    image: string;
    env_vars: Record<string, string>;
  };
  runs: Run[];
}

export default function JobDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [data, setData] = useState<JobDetail | null>(null);
  const [triggering, setTriggering] = useState(false);

  useEffect(() => {
    fetch(`/api/v1/jobs/${id}`)
      .then(r => {
        if (!r.ok) throw new Error("HTTP error " + r.status);
        return r.json();
      })
      .then(data => {
        if (data && data.job) {
          setData(data);
        } else {
          console.error("Invalid data format", data);
        }
      })
      .catch(err => {
        console.error("Failed to fetch job detail:", err);
      });
  }, [id]);

  const triggerRun = async () => {
    setTriggering(true);
    try {
      const res = await fetch(`/api/v1/jobs/${id}/run`, { method: 'POST' });
      const json = await res.json();
      if (res.ok) {
        navigate(`/runs/${json.run_id}`);
      } else {
        alert("Error: " + json.error);
      }
    } catch (err) {
      console.error(err);
    }
    setTriggering(false);
  };

  const handleDelete = async () => {
    if (!window.confirm(`Are you sure you want to delete ${data?.job?.name}? This action cannot be undone.`)) {
      return;
    }
    try {
      const res = await fetch(`/api/v1/jobs/${id}`, { method: 'DELETE' });
      if (res.ok) {
        navigate('/');
      } else {
        const json = await res.json();
        alert("Error: " + json.error);
      }
    } catch (err) {
      console.error(err);
      alert("Failed to delete job");
    }
  };

  if (!data) return <div className="text-muted">Loading job...</div>;

  return (
    <div>
      <Link to="/" className="text-muted flex-gap" style={{ fontSize: '0.875rem', marginBottom: '2rem', display: 'inline-flex' }}>
        <ArrowLeft size={16} /> Back to Jobs
      </Link>
      
      <div className="flex-between">
        <div>
          <h1 style={{ fontSize: '2.5rem', marginBottom: '0.5rem' }}>{data.job.name}</h1>
          <div className="text-muted flex-gap">
            <Terminal size={16} /> {data.job.image}
          </div>
        </div>
        <div className="flex-gap">
          <Link to={`/jobs/${id}/edit`} className="btn btn-secondary">
            Edit Job
          </Link>
          <button className="btn btn-danger" onClick={handleDelete}>
            Delete Job
          </button>
          <button className="btn btn-primary" onClick={triggerRun} disabled={triggering}>
            <Play size={18} fill="currentColor" />
            {triggering ? "Starting..." : "Trigger Run"}
          </button>
        </div>
      </div>

      <h3 className="mt-2 mb-1">Execution History</h3>
      {(!data.runs || data.runs.length === 0) ? (
        <div className="card text-muted">This job has never been run.</div>
      ) : (
        <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
          {data.runs.map((run, i) => (
            <Link 
              to={`/runs/${run.id}`} 
              key={run.id} 
              className="flex-between" 
              style={{ 
                padding: '1rem 1.5rem', 
                borderBottom: i < data.runs.length - 1 ? 'var(--glass-border)' : 'none',
                display: 'flex',
                color: 'var(--text-main)'
              }}
            >
              <div className="flex-gap">
                <span className={`badge badge-${run.status}`}>{run.status}</span>
                <span style={{ fontFamily: 'monospace', fontSize: '0.875rem' }}>{run.id.split('-')[0]}</span>
              </div>
              <div className="flex-gap text-muted" style={{ fontSize: '0.875rem' }}>
                <Clock size={14} />
                {new Date(run.created_at).toLocaleString()}
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
