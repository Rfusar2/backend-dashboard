import requests
from sys import argv
from argparse import ArgumentParser
from sys import argv
from datetime import datetime

URL="http://192.168.1.162:8080"
#URL="http://127.0.0.1:8080"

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
    res = session.post(
        url=f"{URL}/register",
        headers= {
            "Content-Type": "application/json"
        },
        json={
            "name": "Giorgio",
            "password": "password",
            "role": "user",
        }
    )
    print(f"{res.headers=}\n{res.text=}")

elif argv[1] == "viewDB":
    print(requests.post(f"{URL}/viewDB").text)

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
    if argv[1] == "get_session":
        res = session.post(
            url=f"{URL}/session",
            headers= {
                "Content-Type": "application/json"
            },
            json={
                "idUser": "1",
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
                "idUser": "1",
                "site": "google.com",
                "value": "hahaha",
                "lastUpdate": datetime.now().strftime("%Y-%m-%d")
            }
        )
        print(f"{res.headers=}\n{res.text=}")
    if argv[1] == "update_pw":
        res = session.patch(
            url=f"{URL}/data/pw",
            headers= {
                "Content-Type": "application/json"
            },
            json={
                "id": "1",
                "site": "oogle.com",
                "value": "password",
                "lastUpdate": datetime.now().strftime("%Y-%m-%d"),
                "link": "www.cosdf"
            }
        )
        print(f"{res.headers=}\n{res.text=}")
    elif argv[1] == "get_pw":
        res = session.post(
            url=f"{URL}/data/pw",
            headers= {
                "Content-Type": "application/json"
            },
            json={ "idUser": "1" }
        )
        print(f"{res.headers=}\n{res.text=}")


