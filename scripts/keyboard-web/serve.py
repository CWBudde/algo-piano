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
files['/dist/banks/dwg-hybrid-steinway.bank'] = private.parent/'research/steinway/hybrid.gz'
for p in (private/'banks').glob('*.bank'):
    files['/study/'+p.name] = p

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        path = files.get(urlsplit(self.path).path)
        if self.headers.get('Host') != f'{host}:{port}' or not path or not path.is_file():
            return self.send_error(404)
        self.send_response(200)
        self.send_header('Cross-Origin-Resource-Policy','same-origin')
        self.send_header('Cache-Control','no-store')
        self.send_header('Content-type',mimetypes.guess_type(str(path))[0] or 'application/octet-stream')
        self.send_header('Content-Length',str(path.stat().st_size))
        self.end_headers()
        if self.command == 'GET':
            try:
                with path.open('rb') as f:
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
