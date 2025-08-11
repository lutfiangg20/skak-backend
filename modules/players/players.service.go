package players

type IPlayersService interface {
	GetAllPlayers() ([]Player, error)
	InsertPlayer(name string) error
	UpdatePlayPlayer()
	UpdateWinPlayer()
	UpdateDrawPlayer()
	UpdateLosePlayer()
	DeletePlayer()
}

type playersService struct {
	repo IPlayersRepository
}

func NewPlayersService() IPlayersService {
	return &playersService{
		repo: NewPlayersRepository(),
	}
}

func (r *playersService) GetAllPlayers() ([]Player, error) {
	return r.repo.GetAllPlayers()
}

func (r *playersService) InsertPlayer(name string) error {
	return r.repo.InsertPlayer(name)
}
func (r *playersService) UpdatePlayPlayer() {}
func (r *playersService) UpdateWinPlayer()  {}
func (r *playersService) UpdateDrawPlayer() {}
func (r *playersService) UpdateLosePlayer() {}
func (r *playersService) DeletePlayer()     {}
