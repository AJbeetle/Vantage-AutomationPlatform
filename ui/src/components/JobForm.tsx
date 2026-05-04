import { useState } from 'react';
import { Plus, Trash2 } from 'lucide-react';

interface EnvVar {
  key: string;
  value: string;
}

interface JobData {
  name: string;
  image: string;
  env_vars: Record<string, string>;
}

interface JobFormProps {
  initialData?: JobData;
  onSubmit: (data: JobData) => Promise<void>;
  submitLabel: string;
}

export default function JobForm({ initialData, onSubmit, submitLabel }: JobFormProps) {
  const [name, setName] = useState(initialData?.name || '');
  const [image, setImage] = useState(initialData?.image || '');
  const [envVars, setEnvVars] = useState<EnvVar[]>(() => {
    if (!initialData?.env_vars) return [];
    return Object.entries(initialData.env_vars).map(([key, value]) => ({ key, value }));
  });
  const [loading, setLoading] = useState(false);

  const handleAddEnv = () => {
    setEnvVars([...envVars, { key: '', value: '' }]);
  };

  const handleRemoveEnv = (index: number) => {
    setEnvVars(envVars.filter((_, i) => i !== index));
  };

  const handleEnvChange = (index: number, field: 'key' | 'value', val: string) => {
    const updated = [...envVars];
    updated[index][field] = val;
    setEnvVars(updated);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    const envMap: Record<string, string> = {};
    envVars.forEach((ev) => {
      if (ev.key.trim() !== '') {
        envMap[ev.key.trim()] = ev.value;
      }
    });

    await onSubmit({
      name,
      image,
      env_vars: envMap,
    });
    setLoading(false);
  };

  return (
    <form onSubmit={handleSubmit} className="card">
      <div className="form-group">
        <label className="form-label">Job Name</label>
        <input 
          type="text" 
          className="form-control" 
          value={name} 
          onChange={e => setName(e.target.value)} 
          placeholder="e.g. data-pipeline-1"
          required 
        />
      </div>

      <div className="form-group">
        <label className="form-label">Docker Image</label>
        <input 
          type="text" 
          className="form-control" 
          value={image} 
          onChange={e => setImage(e.target.value)} 
          placeholder="e.g. python:3.9-slim"
          required 
        />
      </div>

      <div className="form-group">
        <div className="flex-between">
          <label className="form-label">Environment Variables</label>
          <button type="button" className="btn btn-secondary" style={{ padding: '0.25rem 0.5rem', fontSize: '0.875rem' }} onClick={handleAddEnv}>
            <Plus size={14} /> Add
          </button>
        </div>
        
        {envVars.length === 0 ? (
          <div className="text-muted" style={{ fontSize: '0.875rem', marginTop: '0.5rem' }}>No environment variables added.</div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem', marginTop: '0.5rem' }}>
            {envVars.map((ev, i) => (
              <div key={i} style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
                <input 
                  type="text" 
                  className="form-control" 
                  style={{ flex: 1 }}
                  placeholder="KEY" 
                  value={ev.key} 
                  onChange={e => handleEnvChange(i, 'key', e.target.value)} 
                />
                <span style={{ color: 'var(--text-muted)' }}>=</span>
                <input 
                  type="text" 
                  className="form-control" 
                  style={{ flex: 2 }}
                  placeholder="Value" 
                  value={ev.value} 
                  onChange={e => handleEnvChange(i, 'value', e.target.value)} 
                />
                <button type="button" className="btn btn-danger" style={{ padding: '0.5rem' }} onClick={() => handleRemoveEnv(i)}>
                  <Trash2 size={16} />
                </button>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="mt-2">
        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Saving...' : submitLabel}
        </button>
      </div>
    </form>
  );
}
