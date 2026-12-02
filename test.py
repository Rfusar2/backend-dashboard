import requests
from sys import argv
from argparse import ArgumentParser
from sys import argv
from datetime import datetime

session = requests.Session()
if argv[1] == "insert_user":
    res = session.post(
        url="http://127.0.0.1:8080/register",
        headers= {
            "Content-Type": "application/json"
        },
        json={
            "name": "Riccardo",
            "password": "password",
            "role": "admin",
        }
    )
    print(f"{res.headers=}\n{res.text=}")


else:
    res = session.post(
        url="http://127.0.0.1:8080/login",
        headers= {
            "Content-Type": "application/json"
        },
        json={
            "name": "Riccardo",
            "password": "password",
        }
    )
    print(f"{res.headers=}\n{res.text=}")
    if argv[1] == "insert_pw":
        res = session.put(
            url="http://127.0.0.1:8080/data/pw",
            headers= {
                "Content-Type": "application/json"
            },
            json={
                "id": "1",
                "site": "google.com",
                "value": "hahaha",
                "lastUpdate": datetime.now().strftime("%Y-%m-%d")
            }
        )
        print(f"{res.headers=}\n{res.text=}")
    elif argv[1] == "get_pw":
        res = session.get(
            url="http://127.0.0.1:8080/data/pw",
            headers= {
                "Content-Type": "application/json"
            },
            json={ "idUser": "1" }
        )
        print(f"{res.headers=}\n{res.text=}")

#print(requests.post("http://127.0.0.1:8080/viewDB").text)

#cmd = ArgumentParser(
#    prog="TEST_ENDPOINTS",
#    description="",
#)
#
#cmd.add_argument(
#        "-e","--endpoint",
#        #choices=["login", "register", "logout", "viewDB"],
#        help="Definisci l'endpoint",
#)
#
#cmd.add_argument(
#        "-m","--method",
#        help="Definisci il protocollo",
#)
#
#args = cmd.parse_args()
#
#
#if not args.method or not args.endpoint:
#    cmd.print_help()
#
#URL=f"http://127.0.0.1:8080/{args.endpoint}"
#
#print(f"{URL=} {args.method=}")
#
#if args.endpoint in ["login", "register", "viewDB"]:
#    data = {
#        "name": "Riccardo",
#        "password": "password",
#    }
#    if args.endpoint=="register": data["rule"] = "admin"
#    else: data={}
#
#
#    res = post(
#        url=URL,
#        headers={"Content-Type": "application/json"},
#        json=data
#    )
#
#    print(res.text)

