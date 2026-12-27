# tcpproxy

Use this tool to forward TCP connections from one or more local addresses to upstream TCP services.

## Usage

1. Create a `config.json` with one or more proxy entries:

   ```json
   {
     "proxies": [
       {
         "name": "web",
         "listen": "127.0.0.1:8080",
         "target": "127.0.0.1:80"
       }
     ]
   }
   ```

2. Run the included executable from the extracted `tcpproxy` directory:

   - Windows: `.\tcpproxy.exe -config .\config.json`
   - Linux/macOS: `./tcpproxy -config ./config.json`

Each proxy listens on its `listen` TCP address and forwards connections to `target`. Stop the process with Ctrl+C for a graceful shutdown. Bind only to trusted interfaces and use firewall rules to control access.
