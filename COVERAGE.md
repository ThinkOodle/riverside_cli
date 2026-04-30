# Riverside API Coverage

Source: Riverside Business API v3 docs at https://docs.riverside.fm/quickstart.

| Docs Endpoint | Method/Path | CLI Command | Status |
|---------------|-------------|-------------|--------|
| List Workspace | `GET /api/v3/productions` | `riverside workspace list` | Covered |
| List All Recordings | `GET /api/v3/recordings` | `riverside recording list` | Covered |
| Get Recording | `GET /api/v3/recordings/{recordingId}` | `riverside recording get --id` | Covered |
| Delete Recording | `DELETE /api/v3/recordings/{recordingId}` | `riverside recording delete --id` | Covered |
| List All Exports | `GET /api/v3/exports` | `riverside export list` | Covered |
| Get Export | `GET /api/v3/exports/{exportId}` | `riverside export get --id` | Covered |
| Delete Export | `DELETE /api/v3/exports/{exportId}` | `riverside export delete --id` | Covered |
| Download File | `GET /api/v3/download/file/{id}` | `riverside download file --id --output-file` | Covered |
| Download Transcription File | `GET /api/v3/download/transcription/{recordingId}` | `riverside download transcription --recording-id --type --output-file` | Covered |
| Download Export File | `GET /api/v3/download/export/{exportId}` | `riverside download export --id --output-file` | Covered |
| Create Webinar Registrant | `POST /api/v3/events/{eventId}/registrants` | `riverside registrant create --event-id` | Covered |
| Get Registrants | `GET /api/v3/events/{eventId}/registrants` | `riverside registrant list --event-id` | Covered |

## Notes

- The CLI targets v3 only. Riverside documents v1 and v2 as deprecated with a February 24, 2026 sunset date.
- Download endpoints are implemented as file-writing commands because they return raw media/transcript bytes, often via redirects to signed URLs.
- Webinar `custom_fields` is accepted as arbitrary JSON because the docs describe an object map while the sample request shows an array of label/value entries.
