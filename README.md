# schenker-mcp
MCP server for interfacing with Schenker's Tracking API.
Exposes a single tool called `get_shipment_details` which returns shipment details for a given reference number.

### Build instructions
The server can be built with `go build -o schenker-mcp cmd/schenkermcp/schenkermcp.go`

### Official mode
Official mode uses the official DB Schenker API which requires a valid API key issued by Schenker.

It requires that the reference numbers are in the STT (Schenker Track & Trace) format.

Run with MCP inspector:  
`npx @modelcontextprotocol/inspector "/path/to/schenker-mcp" "official --api-key='YOUR_KEY'`
### Unofficial mode
Unofficial mode uses the unofficial API exposed by the public tracking page on https://www.dbschenker.com/app/tracking-public/. This is only for demonstration purposes and should not be used in production since it's undocumented and subject to change at any time.

Reference numbers can be in any supported format and will be automatically converted to STT format.

Example with MCP inspector:  
`npx @modelcontextprotocol/inspector "/path/to/schenker-mcp" "unofficial"`
### Response format
```
{

  "sttNumber": "SEJKG550511058"
  "sender": {
    "country": "Sweden",
    "location": "Eksjö",
    "name": "UJ / 11573",
    "zipCode": "57591"
  },
  "receiver": {
    "country": "Sweden",
    "location": "Borlänge",
    "name": null,
    "zipCode": "78168"
  },
  "events": [
    {
      "code": "ENT",
      "countryCode": "SE",
      "date": "2025-12-10T15:53:00Z",
      "location": "Jönköping"
    },
    ...
  ],
  "measurements": {
    "pieces": 1,
    "volume": {
      "unit": "CBM",
      "value": 0.022
    },
    "weight": {
      "unit": "KGS",
      "value": 21.3
    }
  },
  "packages": [
    {
      "id": "573313432170018484"
      "events": [
        {
          "code": "COL",
          "date": "2025-12-11T14:00:00Z",
          "location": "Eksjö"
        },
        ...
      ]
    }
  ]
}
```

Sender/receiver name and `packages` is only available in unofficial mode.