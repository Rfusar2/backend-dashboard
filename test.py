from requests import post
from sys import argv
from argparse import ArgumentParser

cmd = ArgumentParser(
    prog="TEST_ENDPOINTS",
    description="",
)

cmd.add_argument(
        "-e","--endpoint",
        choices=["login", "register", "logout", "viewDB"],
        help="Definisci l'endpoint",
)

cmd.add_argument(
        "-m","--method",
        help="Definisci il protocollo",
)

args = cmd.parse_args()


if not args.method or not args.endpoint:
    cmd.print_help()



URL=f"http://127.0.0.1:8080/{args.endpoint}"

if args.endpoint in ["login", "register", "viewDB"]:
    data = {
        "name": "Riccardo",
        "password": "password",
    }
    if args.endpoint=="register": data["rule"] = "admin"
    else: data={}


    res = post(
        url=URL,
        headers={"Content-Type": "application/json"},
        json=data
    )

    print(res.text)
