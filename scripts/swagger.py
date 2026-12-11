"""Combine the generated catalog gateway contract with the native REST routes."""
import json
from pathlib import Path

doc = json.loads(Path("api/game.swagger.json").read_text())
doc["info"] = {"title": "GameBacklog API", "version": "1.0"}
defs = doc["definitions"]
def ref(name):
    return {"$ref": "#/definitions/" + name}
def obj(**props):
    return {"type": "object", "properties": props}
def arr(item):
    return {"type": "array", "items": item}
string = {"type": "string"}
integer = {"type": "integer", "format": "int64"}
defs["GameCard"] = obj(id=integer,title=string,genre=string,tags=arr(string),age=string,cover=string,description=string)
defs["GameInput"] = obj(**{k:v for k,v in defs["GameCard"]["properties"].items() if k!="id"})
defs["Account"] = obj(id=integer,name=string)
defs["Entry"] = obj(Status={"type":"string","enum":["planned","playing","completed","dropped"]},Hours={"type":"number","minimum":0},Rating={"type":"integer","minimum":1,"maximum":10,"x-nullable":True},Favorite={"type":"boolean"})
defs["LibraryItem"] = obj(game_id=integer,**defs["Entry"]["properties"])
defs["Recommendation"] = obj(game=ref("GameCard"),score=integer,reasons=arr(string))
def route(method,path,title,response,body=None,query=()):
    parts = [v[1:-1] for v in path.split("/") if v.startswith("{")]
    params = [dict(name=v, **{"in":"path"}, required=True, **integer) for v in parts]
    for v in query:
        params.append(dict(name=v, **{"in":"query"},required=v=="game_id",**(integer if v=="game_id" else string)))
    if body:
        params.append({"name":"body","in":"body","required":True,"schema":body})
    doc["paths"].setdefault(path,{})[method]={"summary":title,"tags":["Каталог" if path.startswith("/games") else "Личная библиотека"],"parameters":params,"responses":{"200":{"description":"Успешно","schema":response},"400":{"description":"Ошибка запроса"},"404":{"description":"Запись не найдена"}}}
route("get","/games","Найти игры",arr(ref("GameCard")),query=["q"])
route("post","/games","Добавить игру",ref("GameCard"),ref("GameInput"))
route("get","/games/{id}","Карточка игры",ref("GameCard"))
route("patch","/games/{id}","Изменить карточку",ref("GameCard"),ref("GameInput"))
route("get","/games/{id}/stats","Общая статистика",obj(completed=integer,average_rating={"type":"number","x-nullable":True}))
route("get","/users","Список аккаунтов",arr(ref("Account")))
route("post","/users","Создать аккаунт",ref("Account"),obj(name=string))
route("get","/users/{id}","Выбрать аккаунт",ref("Account"))
lib="/users/{id}/library"
route("get",lib,"Коллекция",arr(ref("LibraryItem")),query=["status","favorite"])
route("post",lib,"Добавить в коллекцию",ref("Entry"),obj(game_id=integer))
route("patch",lib+"/{game}","Обновить прогресс",ref("Entry"),ref("Entry"))
route("delete",lib+"/{game}","Удалить из коллекции",{"x-nullable":True})
route("get","/users/{id}/recommendations","Получить рекомендации",arr(ref("Recommendation")),query=["game_id"])
route("get","/users/{id}/stats","Личная статистика",obj(games=integer,completed=integer,hours={"type":"number"}))
doc["paths"]["/users/{id}/avatar"] = {
    "parameters":[{"name":"id","in":"path","required":True,**integer}],
    "get":{"summary":"Аватар профиля","produces":["image/jpeg","image/png"],"responses":{"200":{"description":"Изображение","schema":{"type":"file"}},"204":{"description":"Аватар ещё не задан"}}},
    "put":{"summary":"Сохранить аватар","consumes":["image/jpeg","image/png"],"parameters":[{"name":"image","in":"body","required":True,"schema":{"type":"string","format":"binary"}}],"responses":{"204":{"description":"Аватар сохранён"},"400":{"description":"Некорректное изображение"},"413":{"description":"Файл больше 512 КиБ"}}}
}
Path("web/swagger.json").write_text(json.dumps(doc,ensure_ascii=False,indent=2)+"\n")
