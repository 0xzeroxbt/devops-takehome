// WebSocket connection management
class WebSocketManager {
    constructor() {
        this.ws = null;
        this.isConnected = false;
        this.reconnectAttempts = 0;
        this.messages = [];
        this.service3Numbers = [];
        this.service3Stats = { min: null, max: null };
        this.lastTimestamp = null;
        this.lastEchoMessage = null;
        
        this.initializeUI();
        this.bindEvents();
    }

    initializeUI() {
        this.elements = {
            toggleButton: document.getElementById('toggleButton'),
            connectionStatus: document.getElementById('connectionStatus'),
            messagesPane: document.getElementById('messagesPane'),
            timestampDisplay: document.getElementById('timestampDisplay'),
            numbersDisplay: document.getElementById('numbersDisplay'),
            minNumber: document.getElementById('minNumber'),
            maxNumber: document.getElementById('maxNumber'),
            messageInput: document.getElementById('messageInput'),
            sendButton: document.getElementById('sendButton'),
            echoDisplay: document.getElementById('echoDisplay')
        };
    }

    bindEvents() {
        // Toggle button
        this.elements.toggleButton.addEventListener('click', () => {
            if (this.isConnected) {
                this.disconnect();
            } else {
                this.connect();
            }
        });

        // Send button
        this.elements.sendButton.addEventListener('click', () => {
            this.sendMessage();
        });

        // Enter key in input
        this.elements.messageInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.sendMessage();
            }
        });
    }

    connect() {
        try {
            this.updateConnectionStatus('Connecting...', 'text-yellow-500');
            this.elements.toggleButton.disabled = true;
            
            this.ws = new WebSocket(CONFIG.SERVICE_2_URL);
            
            this.ws.onopen = () => {
                console.log('Connected to service-2');
                this.isConnected = true;
                this.reconnectAttempts = 0;
                this.updateConnectionStatus('Connected', 'text-green-500');
                this.elements.toggleButton.textContent = 'Stop Service';
                this.elements.toggleButton.disabled = false;
                this.elements.toggleButton.className = 'bg-red-500 hover:bg-red-600 text-white font-bold py-3 px-8 rounded-lg transition duration-300 ease-in-out transform hover:scale-105';
                this.elements.messageInput.disabled = false;
                this.elements.sendButton.disabled = false;
                this.addMessage('System', 'Connected to service-2');
            };

            this.ws.onmessage = (event) => {
                this.handleMessage(event.data);
            };

            this.ws.onclose = (event) => {
                console.log('Disconnected from service-2', event);
                this.isConnected = false;
                this.updateConnectionStatus('Disconnected', 'text-red-500');
                this.elements.toggleButton.textContent = 'Start Service';
                this.elements.toggleButton.disabled = false;
                this.elements.toggleButton.className = 'bg-blue-500 hover:bg-blue-600 text-white font-bold py-3 px-8 rounded-lg transition duration-300 ease-in-out transform hover:scale-105';
                this.elements.messageInput.disabled = true;
                this.elements.sendButton.disabled = true;
                this.addMessage('System', 'Disconnected from service-2');
                
                // Auto-reconnect if not manually disconnected
                if (event.code !== 1000 && this.reconnectAttempts < CONFIG.MAX_RECONNECT_ATTEMPTS) {
                    setTimeout(() => this.reconnect(), CONFIG.RECONNECT_DELAY);
                }
            };

            this.ws.onerror = (error) => {
                console.error('WebSocket error:', error);
                this.addMessage('System', 'Connection error occurred');
            };

        } catch (error) {
            console.error('Failed to connect:', error);
            this.updateConnectionStatus('Connection failed', 'text-red-500');
            this.elements.toggleButton.disabled = false;
        }
    }

    disconnect() {
        if (this.ws && this.isConnected) {
            this.ws.close(1000, 'User disconnected');
        }
    }

    reconnect() {
        this.reconnectAttempts++;
        console.log(`Reconnection attempt ${this.reconnectAttempts}/${CONFIG.MAX_RECONNECT_ATTEMPTS}`);
        this.addMessage('System', `Reconnection attempt ${this.reconnectAttempts}/${CONFIG.MAX_RECONNECT_ATTEMPTS}`);
        this.connect();
    }

    handleMessage(data) {
        try {
            const message = JSON.parse(data);
            console.log('Received message:', message);

            // Add to all messages
            this.addMessage(message.service || 'Unknown', JSON.stringify(message.data));

            // Handle different service messages
            switch (message.service) {
                case 'service-2':
                    this.handleService2Echo(message.data);
                    break;
                case 'service-3':
                    this.handleService3Number(message.data);
                    break;
                case 'service-4':
                    this.handleService4Timestamp(message.data);
                    break;
            }
        } catch (error) {
            console.error('Failed to parse message:', error);
            this.addMessage('System', 'Received invalid message format');
        }
    }

    handleService2Echo(data) {
        this.lastEchoMessage = data;
        this.updateEchoDisplay();
    }

    handleService3Number(data) {
        const number = parseInt(data);
        if (!isNaN(number)) {
            // Add to numbers array (keep only last 10)
            this.service3Numbers.push(number);
            if (this.service3Numbers.length > CONFIG.MAX_NUMBERS_DISPLAY) {
                this.service3Numbers.shift();
            }

            // Update min/max
            if (this.service3Stats.min === null || number < this.service3Stats.min) {
                this.service3Stats.min = number;
            }
            if (this.service3Stats.max === null || number > this.service3Stats.max) {
                this.service3Stats.max = number;
            }

            this.updateNumbersDisplay();
        }
    }

    handleService4Timestamp(data) {
        if (data && data.timestamp) {
            this.lastTimestamp = data.timestamp;
            this.updateTimestampDisplay();
        }
    }

    sendMessage() {
        const message = this.elements.messageInput.value.trim();
        if (message && this.isConnected) {
            this.ws.send(message);
            this.elements.messageInput.value = '';
            this.addMessage('You', message);
        }
    }

    addMessage(source, content) {
        const timestamp = new Date().toLocaleTimeString();
        this.messages.push({ timestamp, source, content });
        
        // Keep only recent messages
        if (this.messages.length > CONFIG.MAX_MESSAGES_DISPLAY) {
            this.messages.shift();
        }
        
        this.updateMessagesDisplay();
    }

    updateMessagesDisplay() {
        const messagesHTML = this.messages.map(msg => {
            const sourceClass = msg.source === 'System' ? 'text-blue-600' : 
                               msg.source === 'You' ? 'text-green-600' : 'text-purple-600';
            return `
                <div class="mb-2 text-sm">
                    <span class="text-gray-500">${msg.timestamp}</span>
                    <span class="${sourceClass} font-medium">[${msg.source}]</span>
                    <span class="text-gray-800">${msg.content}</span>
                </div>
            `;
        }).join('');
        
        this.elements.messagesPane.innerHTML = messagesHTML || '<div class="text-gray-500 text-sm">No messages yet...</div>';
        this.elements.messagesPane.scrollTop = this.elements.messagesPane.scrollHeight;
    }

    updateTimestampDisplay() {
        if (this.lastTimestamp) {
            const date = new Date(this.lastTimestamp * 1000);
            const formattedDate = date.toLocaleString('en-US', {
                weekday: 'long',
                year: 'numeric',
                month: 'long',
                day: 'numeric',
                hour: '2-digit',
                minute: '2-digit',
                second: '2-digit',
                timeZoneName: 'short'
            });
            
            this.elements.timestampDisplay.innerHTML = `
                <div class="text-lg font-mono text-blue-700">${formattedDate}</div>
                <div class="text-xs text-gray-600 mt-1">Unix timestamp: ${this.lastTimestamp}</div>
            `;
        }
    }

    updateNumbersDisplay() {
        if (this.service3Numbers.length === 0) {
            this.elements.numbersDisplay.innerHTML = '<div class="text-gray-500 text-sm">No numbers received yet...</div>';
            return;
        }

        const numbersHTML = this.service3Numbers.map((num, index) => {
            const isLatest = index === this.service3Numbers.length - 1;
            return `
                <div class="inline-block mr-2 mb-2 px-3 py-1 ${isLatest ? 'bg-blue-100 border-blue-300' : 'bg-gray-100 border-gray-300'} border rounded-lg">
                    <span class="font-mono text-sm ${isLatest ? 'text-blue-800 font-semibold' : 'text-gray-700'}">${num.toLocaleString()}</span>
                </div>
            `;
        }).join('');

        this.elements.numbersDisplay.innerHTML = numbersHTML;
        this.elements.minNumber.textContent = this.service3Stats.min ? this.service3Stats.min.toLocaleString() : '-';
        this.elements.maxNumber.textContent = this.service3Stats.max ? this.service3Stats.max.toLocaleString() : '-';
    }

    updateEchoDisplay() {
        if (this.lastEchoMessage) {
            const timestamp = new Date().toLocaleTimeString();
            this.elements.echoDisplay.innerHTML = `
                <div class="text-sm text-gray-600">${timestamp}</div>
                <div class="text-lg text-green-700 font-medium mt-1">${this.lastEchoMessage}</div>
            `;
        }
    }

    updateConnectionStatus(status, className) {
        this.elements.connectionStatus.innerHTML = `<span class="${className}">${status}</span>`;
    }
}

// Initialize the application when the page loads
document.addEventListener('DOMContentLoaded', () => {
    console.log('Initializing Service-1 Dashboard...');
    new WebSocketManager();
});