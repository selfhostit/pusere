"""Write Python workers that talk to a pusere app.

from plasto_worker import Client, every

app = Client()  # reads PUSERE_URL, PUSERE_WORKER and PUSERE_WORKER_PASSWORD

def check():
    app.create("items", {"title": "Hello"})

every(60, check, app)
"""

from .client import ApiError, Client
from .loop import every

__all__ = ["ApiError", "Client", "every"]
