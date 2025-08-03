import requests
import subprocess
import os

try:
    subprocess.run(['curl', '--version'], check=True)
except Exception as e:
    print("Curl missing:", e)
    exit(1)

api_key = os.getenv('API_KEY')
if not api_key:
    raise RuntimeError("Missing environment variable API_KEY")

response = requests.get("https://api.github.com")
print(response.json())
