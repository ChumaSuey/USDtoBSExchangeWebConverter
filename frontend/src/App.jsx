import { useState, useEffect } from 'react';

export default function App() {
  const [amounts, setAmounts] = useState({ VES_TO_USD: "1000", USD_TO_VES: "1" });
  const [type, setType] = useState("VES_TO_USD");
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const amount = amounts[type];

  const fetchConversion = async (currentAmount, currentType) => {
    if (!currentAmount || isNaN(currentAmount) || parseFloat(currentAmount) <= 0) {
      setData(null);
      return;
    }
    
    setLoading(true);
    setError(null);
    try {
      const response = await fetch(`/api/convert?amount=${currentAmount}&type=${currentType}`);
      if (!response.ok) throw new Error("Error al sincronizar tasas");
      const result = await response.json();
      setData(result);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const delayDebounce = setTimeout(() => {
      fetchConversion(amount, type);
    }, 250);
    return () => clearTimeout(delayDebounce);
  }, [amount, type]);

  const handleReset = () => {
    setAmounts(prev => ({ ...prev, [type]: "" }));
    setData(null);
    setError(null);
  };

  return (
    <div style={{ maxWidth: '400px', margin: '40px auto', padding: '20px', background: '#18181b', color: '#f4f4f5', borderRadius: '12px', border: '1px solid #27272a', fontFamily: 'sans-serif' }}>
      <h2 style={{ textAlign: 'center', color: '#34d399', marginBottom: '20px' }}>Conversor de Divisas</h2>
      
      <div style={{ display: 'flex', flexDirection: 'column', gap: '15px', marginBottom: '20px' }}>
        <div>
          <label style={{ display: 'block', fontSize: '12px', color: '#a1a1aa', marginBottom: '5px', fontWeight: 'bold' }}>Monto</label>
          <div style={{ display: 'flex', gap: '8px' }}>
            <input 
              type="number" 
              value={amount} 
              onChange={(e) => setAmounts(prev => ({ ...prev, [type]: e.target.value }))}
              placeholder="0.00"
              style={{ flex: 1, padding: '10px', background: '#09090b', border: '1px solid #27272a', borderRadius: '6px', color: '#fff', boxSizing: 'border-box' }}
            />
            <button 
              onClick={handleReset}
              style={{ padding: '0 15px', background: '#27272a', border: '1px solid #3f3f46', borderRadius: '6px', color: '#e4e4e7', cursor: 'pointer', fontSize: '13px', fontWeight: 'bold', transition: 'background 0.2s' }}
              onMouseOver={(e) => e.target.style.background = '#3f3f46'}
              onMouseOut={(e) => e.target.style.background = '#27272a'}
            >
              Limpiar
            </button>
          </div>
        </div>

        {/* Direction Segmented Buttons with switched order */}
        <div>
          <label style={{ display: 'block', fontSize: '12px', color: '#a1a1aa', marginBottom: '6px', fontWeight: 'bold' }}>Dirección</label>
          <div style={{ display: 'flex', background: '#09090b', padding: '4px', borderRadius: '8px', border: '1px solid #27272a' }}>
            
            {/* VES to Foreign is now FIRST on the left side */}
            <button
              onClick={() => setType("VES_TO_USD")}
              style={{
                flex: 1,
                padding: '10px 0',
                fontSize: '13px',
                fontWeight: 'bold',
                borderRadius: '6px',
                cursor: 'pointer',
                border: 'none',
                transition: 'all 0.15s ease',
                background: type === "VES_TO_USD" ? "#27272a" : "transparent",
                color: type === "VES_TO_USD" ? "#34d399" : "#71717a",
              }}
            >
              VES a Divisas
            </button>

            {/* Foreign to VES is now SECOND on the right side */}
            <button
              onClick={() => setType("USD_TO_VES")}
              style={{
                flex: 1,
                padding: '10px 0',
                fontSize: '13px',
                fontWeight: 'bold',
                borderRadius: '6px',
                cursor: 'pointer',
                border: 'none',
                transition: 'all 0.15s ease',
                background: type === "USD_TO_VES" ? "#27272a" : "transparent",
                color: type === "USD_TO_VES" ? "#34d399" : "#71717a",
              }}
            >
              Divisas a VES
            </button>

          </div>
        </div>
      </div>

      {loading && <p style={{ color: '#71717a', fontSize: '14px', textAlign: 'center' }}>Actualizando tasas...</p>}
      {error && <p style={{ color: '#f87171', fontSize: '14px', textAlign: 'center' }}>{error}</p>}

      {data && !loading && (
        <div style={{ borderTop: '1px solid #27272a', paddingTop: '15px' }}>
          
          <h3 style={{ fontSize: '11px', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.05em', margin: '0 0 10px 2px', fontWeight: 'bold' }}>
            Tasas
          </h3>

          <div style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}>
            {/* Tasa Oficial Row */}
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px', background: '#09090b', borderRadius: '6px' }}>
              <div>
                <span style={{ fontSize: '12px', fontWeight: 'bold', color: '#a1a1aa' }}>USD (BCV)</span>
                <div style={{ fontSize: '11px', color: '#71717a' }}>Tasa: {data.official_rate.toFixed(4)}</div>
              </div>
              <span style={{ fontSize: '18px', fontWeight: 'bold', color: '#34d399' }}>
                {type === "USD_TO_VES" ? "Bs. " : "$ "}{data.result_bcv.toFixed(2)}
              </span>
            </div>

            {/* Euro Row */}
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px', background: '#09090b', borderRadius: '6px' }}>
              <div>
                <span style={{ fontSize: '12px', fontWeight: 'bold', color: '#a1a1aa' }}>EUR (BCV)</span>
                <div style={{ fontSize: '11px', color: '#71717a' }}>Tasa: {data.euro_rate?.toFixed(4) || "0.0000"}</div>
              </div>
              <span style={{ fontSize: '18px', fontWeight: 'bold', color: '#3b82f6' }}>
                {type === "USD_TO_VES" ? "Bs. " : "€ "}{data.result_euro?.toFixed(2) || "0.00"}
              </span>
            </div>

            {/* Tasa Promedio Row */}
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px', background: '#09090b', borderRadius: '6px' }}>
              <div>
                <span style={{ fontSize: '12px', fontWeight: 'bold', color: '#a1a1aa' }}>USD (PROMEDIO)</span>
                <div style={{ fontSize: '11px', color: '#71717a' }}>Tasa: {data.average_rate.toFixed(4)}</div>
              </div>
              <span style={{ fontSize: '18px', fontWeight: 'bold', color: '#fbbf24' }}>
                {type === "USD_TO_VES" ? "Bs. " : "$ "}{data.result_avg.toFixed(2)}
              </span>
            </div>
          </div>

        </div>
      )}

      <p style={{ textAlign: 'center', fontSize: '11px', color: '#52525b', marginTop: '16px', marginBottom: '0' }}>
        by Absolute Quantum (Chuma, Nepta)
      </p>
    </div>
  );
}