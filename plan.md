Будет разделение на сервисы 

Эндпоинты
users 

type Users struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	Name     string             `bson:"name"`
	Role     string             `bson:"role"`
	Password string             `bson:"password"`
}

Рагистрация
{
    "Name"
    "Password" //хешируеться
    "Role"
}

Логин
{
    "Name"
    "Password" 
}


URL 

type URL struct {
	ID         primitive.ObjectID `bson:"_id"`
	UserID     primitive.ObjectID `bson:"user_id"`
	AuthorName string             `bson:"author_name"`
	InputURL   string             `bson:"imput_url"`
	ShortURL   string             `bson:"short_url"`
}


Создать //Закрытый эндпоинт логином 
Post
{
    AuthorName string (Через jwt)
    InputURL   string
    ShortURL   string
}

Выдать список всех ссылок (главный экран)
Get
return
{
    AuthorName string
    InputURL   string
    ShortURL   string  
}

Удалить //Закрытый эндпоинт логином 
{
    ID
}

Деактивировать (софт делит в последствии востановление) //Закрытый эндпоинт логином 
{
    ID
}


Учёт перехода по ссылке от пользователей 


ВСЁ ЕЩЕ АКТУАЛЬНО ДЛЯ USER
Риализовать сохранение токена в базу
Риализовать мидл вайр для закрытых эндпоинтов
