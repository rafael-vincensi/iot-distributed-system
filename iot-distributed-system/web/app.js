const envChart = new Chart(document.getElementById('envChart'), {
    type: 'line',
    data: {
        labels: [],
        datasets: [
            { label: 'Temperatura (°C)', data: [], borderColor: '#f97316', tension: 0.3 },
            { label: 'Umidade (%)', data: [], borderColor: '#38bdf8', tension: 0.3 }
        ]
    },
    options: { responsive: true, plugins: { title: { display: true, text: 'Temperatura & Umidade', color: '#f8fafc' } } }
});

const lumChart = new Chart(document.getElementById('lumChart'), {
    type: 'line',
    data: {
        labels: [],
        datasets: [
            { label: 'Luminosidade (lux)', data: [], borderColor: '#eab308', tension: 0.3 }
        ]
    },
    options: { responsive: true, plugins: { title: { display: true, text: 'Luminosidade', color: '#f8fafc' } } }
});

async function updateDashboard() {
    try {
        const res = await fetch('/api/sensor/data');
        const data = await res.json();
        if (!data || data.length === 0) return;

        const lastTemp = data.find(r => r.type === 'temperature');
        const lastHum = data.find(r => r.type === 'humidity');
        const lastLum = data.find(r => r.type === 'luminosity');
        const lastMot = data.find(r => r.type === 'motion');

        if (lastTemp) document.getElementById('last-temp').innerText = `${lastTemp.value} °C`;
        if (lastHum)  document.getElementById('last-hum').innerText  = `${lastHum.value} %`;
        if (lastLum)  document.getElementById('last-lum').innerText  = `${lastLum.value} lux`;
        if (lastMot)  document.getElementById('last-mot').innerText  = lastMot.value === 1 ? 'Detectado' : 'Ausente';

        const temps = data.filter(r => r.type === 'temperature').slice(0, 15).reverse();
        const hums  = data.filter(r => r.type === 'humidity').slice(0, 15).reverse();
        const lums  = data.filter(r => r.type === 'luminosity').slice(0, 15).reverse();

        envChart.data.labels = temps.map(r => new Date(r.timestamp).toLocaleTimeString());
        envChart.data.datasets[0].data = temps.map(r => r.value);
        envChart.data.datasets[1].data = hums.map(r => r.value);
        envChart.update('none');

        lumChart.data.labels = lums.map(r => new Date(r.timestamp).toLocaleTimeString());
        lumChart.data.datasets[0].data = lums.map(r => r.value);
        lumChart.update('none');

        const tbody = document.getElementById('readings-table');
        tbody.innerHTML = data.slice(0, 15).map(r => `
            <tr>
                <td><strong>${r.sensorId}</strong></td>
                <td>${r.type}</td>
                <td>${r.type === 'motion' ? (r.value === 1 ? '1 (Detectado)' : '0 (Ausente)') : r.value}</td>
                <td>${new Date(r.timestamp).toLocaleString()}</td>
            </tr>
        `).join('');

    } catch (err) {
        console.error('Erro ao buscar dados da API:', err);
    }
}

updateDashboard();
setInterval(updateDashboard, 3000);
