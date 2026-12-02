import requests
from sys import argv
from argparse import ArgumentParser
from sys import argv
from datetime import datetime

#URL="http://172.17.0.2:8080"
URL="http://127.0.0.1:8080"

session = requests.Session()
if argv[1] == "insert_user":
    res = session.post(
        url=f"{URL}/register",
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
        url=f"{URL}/login",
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
            url=f"{URL}/data/pw",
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
            url=f"{URL}/data/pw",
            headers= {
                "Content-Type": "application/json"
            },
            json={ "idUser": "1" }
        )
        print(f"{res.headers=}\n{res.text=}")

#print(requests.post("{URL}/viewDB").text)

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
#URL=f"{URL}/{args.endpoint}"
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

