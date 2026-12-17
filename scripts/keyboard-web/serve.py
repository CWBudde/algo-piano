"""Local web demo with private keyboard banks kept outside web/."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import mimetypes, os, shutil
from pathlib import Path
from urllib.parse import urlsplit

web = Path(__file__).resolve().parents[2]/'web'
private = Path(os.environ.get("KEYS_STUDY", Path.home()/".cache/keys-study"))/'keyboard-web'
host, port = '127.0.0.1', 42787
files = {'/':web/'index.html'}
for pattern in ('*.html','*.js','*.css','*.png','*.mid','*.wasm','*.webmanifest','dist/banks/*.bank','dist/assets/ir/*.wav'):
    for path in web.glob(pattern):
        files['/'+str(path.relative_to(web))] = path
files['/dist/piano.wasm'] = private/'piano.wasm'
hybrids = {sound: private.parent/'research'/sound/'hybrid.gz'
           for sound in ('steinway', 'meta-upright')}
sustains = {strike: strike.parent/'experiments/longfit/refit.gz' for strike in hybrids.values()}
for sound, strike in hybrids.items():
    files[f'/dist/banks/dwg-hybrid-{sound}.bank'] = strike
for p in (private/'banks').glob('*.bank'):
    files['/study/'+p.name] = p

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        path = files.get(urlsplit(self.path).path)
        if self.headers.get('Host') != f'{host}:{port}' or not path or not path.is_file():
            return self.send_error(404)
        size = path.stat().st_size
        # Ship the original strike and refined sustain in one request.
        sustain = sustains.get(path)
        paired = sustain is not None and sustain.is_file()
        header = b'HYB1' + size.to_bytes(4, 'little') if paired else b''
        if paired:
            size += len(header) + sustain.stat().st_size
        self.send_response(200)
        if path == private/'piano.wasm':
            sounds = [name for name, strike in hybrids.items() if strike.is_file()]
            self.send_header('X-Piano-Hybrids', ','.join(sounds))
            if 'steinway' in sounds and sustains[hybrids['steinway']].is_file():
                self.send_header('X-Piano-Default-Model', 'dwg-hybrid')
        self.send_header('Cross-Origin-Resource-Policy','same-origin')
        self.send_header('Cache-Control','no-store')
        self.send_header('Content-type',mimetypes.guess_type(str(path))[0] or 'application/octet-stream')
        self.send_header('Content-Length',str(size))
        self.end_headers()
        if self.command == 'GET':
            try:
                self.wfile.write(header)
                for source in ((path, sustain) if paired else (path,)):
                    with source.open('rb') as f:
                        shutil.copyfileobj(f,self.wfile)
            except (BrokenPipeError,ConnectionResetError):
                pass
    do_HEAD = do_GET
    def log_message(self,*args):
        pass

if __name__ == '__main__':
    if not files['/dist/piano.wasm'].exists() or len(list((private/'banks').glob('*.bank'))) != 22:
        raise SystemExit('Build private WASM and pack the study banks first')
    print(f'http://{host}:{port}/',flush=True)
    ThreadingHTTPServer((host,port),Handler).serve_forever()
