package players

import (
	"fmt"
	"skak-backend/config"

	"github.com/jmoiron/sqlx"
)

type IPlayersRepository interface {
	GetAllPlayers() ([]Player, error)
	InsertPlayer(name string) error
	UpdateWinPlayer() error
	UpdateDrawPlayer() error
	UpdateLosePlayer() error
	DeletePlayer()
}

type playersRepository struct {
	db *sqlx.DB
}

func NewPlayersRepository() IPlayersRepository {
	return &playersRepository{
		db: config.Db,
	}
}

func (r *playersRepository) GetAllPlayers() ([]Player, error) {
	players := []Player{}
	if err := r.db.Select(&players, "select id,name,play,win,draw,lose from players"); err != nil {
		fmt.Println("db error", err)
		return []Player{}, err
	}

	return players, nil
}

func (r *playersRepository) InsertPlayer(name string) error {
	_, err := r.db.Exec("insert into players (name) values (?)", name)
	if err != nil {
		fmt.Println("db error", err)
		return err
	}
	return nil
}

func (r *playersRepository) UpdateWinPlayer() error {
	_, err := r.db.Exec(`
    update players 
    set win = win + ?,
    set play = play + ?
    `, 1, 1)
	if err != nil {
		fmt.Println("db error", err)
		return err
	}
	return nil
}

func (r *playersRepository) UpdateDrawPlayer() error {
	_, err := r.db.Exec(`
    update players 
    set draw = draw + ?,
    set play = play + ?
    `, 1, 1)
	if err != nil {
		fmt.Println("db error", err)
		return err
	}
	return nil
}

func (r *playersRepository) UpdateLosePlayer() error {
	_, err := r.db.Exec(`
    update players 
    set lose = lose + ?,
    set play = play + ?
    `, 1, 1)
	if err != nil {
		fmt.Println("db error", err)
		return err
	}
	return nil
}
func (r *playersRepository) DeletePlayer() {}
