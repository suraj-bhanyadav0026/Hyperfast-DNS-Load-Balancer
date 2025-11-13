# TODO List for Frontend and Controller Enhancements

## 1. Enhance Controller with Metrics and Logs
- [x] Add metrics struct and counters in controller/main.go
- [x] Add /metrics endpoint (JSON with query count, backend selections)
- [x] Add /logs endpoint (array of recent log entries)
- [x] Add CORS middleware to allow frontend connections
- [x] Update controller to log backend selections and health checks

## 2. Create Frontend Directory and Files
- [ ] Create frontend/ directory
- [ ] Create frontend/index.html (main dashboard HTML)
- [ ] Create frontend/app.js (JavaScript for API calls, real-time updates)
- [ ] Create frontend/styles.css (Bootstrap + custom styles for beauty)

## 3. Implement Frontend Features
- [ ] Dashboard: Backends table (ID, address, port, weight, healthy, latency, last seen)
- [ ] Strategy selector (dropdown to set strategy)
- [ ] Add backend form (input fields, submit button)
- [ ] Metrics charts (using Chart.js: queries over time, backend usage)
- [ ] Logs display (scrollable list of recent logs)
- [ ] Real-time polling every 5 seconds for updates
- [ ] Error handling and loading states

## 4. Testing and Demo
- [ ] Run docker-compose up to start services
- [ ] Open frontend/index.html in browser
- [ ] Test adding backends, changing strategy, viewing metrics/logs
- [ ] Ensure real-time updates and no connection issues
- [ ] Final polish for hackathon demo
