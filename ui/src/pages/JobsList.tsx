import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { Play, Box } from 'lucide-react';

interface Job {
  id: string;
  name: string;
  image: string;
  created_at: string;
}

export default function JobsList() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch('/api/v1/jobs')
      .then(r => {
        if (!r.ok) throw new Error("HTTP error " + r.status);
        return r.json();
      })
      .then(data => {
        setJobs(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch(err => {
        console.error("Failed to fetch jobs:", err);
        setJobs([]);
        setLoading(false);
      });
  }, []);

  if (loading) return <div className="text-muted">Loading jobs...</div>;

  return (
    <div>
      <div className="flex-between mb-1">
        <h2>Defined Jobs</h2>
        <Link to="/jobs/new" className="btn btn-primary">
          <Box size={16} />
          Create New Job
        </Link>
      </div>
      
      {jobs.length === 0 ? (
        <div className="card text-muted text-center" style={{ padding: '3rem 1rem' }}>
          <Box size={48} color="var(--text-muted)" style={{ margin: '0 auto', marginBottom: '1rem', opacity: 0.5 }} />
          No jobs found. Create one to get started!
        </div>
      ) : (
        <div className="grid-2 mt-1">
          {jobs.map(job => (
            <Link to={`/jobs/${job.id}`} key={job.id} className="card" style={{ display: 'block' }}>
              <div className="flex-between">
                <h3 className="flex-gap" style={{ margin: 0 }}>
                  <Box size={20} color="var(--primary)" />
                  {job.name}
                </h3>
                <Play size={18} color="var(--text-muted)" />
              </div>
              <div className="mt-1 text-muted" style={{ fontSize: '0.875rem' }}>
                Image: {job.image}
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
