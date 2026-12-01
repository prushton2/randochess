package rulesetfunctions

import (
	"prushton.com/randochess/v2/board"
)

func SplitsiesInitBoard(self *board.Board) error {

	self.Pieces[0].SetPieceTeam(board.Black)
	self.Pieces[0].SetPieceType(board.Rook)

	self.Pieces[1].SetPieceTeam(board.Black)
	self.Pieces[1].SetPieceType(board.Knight)

	self.Pieces[2].SetPieceTeam(board.Black)
	self.Pieces[2].SetPieceType(board.Queen)

	self.Pieces[3].SetPieceTeam(board.Black)
	self.Pieces[3].SetPieceType(board.Bishop)

	for i := range 4 {
		self.Pieces[8+i].SetPieceTeam(board.Black)
		self.Pieces[8+i].SetPieceType(board.Pawn)
	}

	self.Pieces[4].SetPieceTeam(board.White)
	self.Pieces[4].SetPieceType(board.Bishop)

	self.Pieces[5].SetPieceTeam(board.White)
	self.Pieces[5].SetPieceType(board.Queen)

	self.Pieces[6].SetPieceTeam(board.White)
	self.Pieces[6].SetPieceType(board.Knight)

	self.Pieces[7].SetPieceTeam(board.White)
	self.Pieces[7].SetPieceType(board.Rook)

	for i := range 4 {
		self.Pieces[12+i].SetPieceTeam(board.White)
		self.Pieces[12+i].SetPieceType(board.Pawn)
	}

	// Bottom

	self.Pieces[56].SetPieceTeam(board.Black)
	self.Pieces[56].SetPieceType(board.Rook)

	self.Pieces[57].SetPieceTeam(board.Black)
	self.Pieces[57].SetPieceType(board.Knight)

	self.Pieces[58].SetPieceTeam(board.Black)
	self.Pieces[58].SetPieceType(board.King)

	self.Pieces[59].SetPieceTeam(board.Black)
	self.Pieces[59].SetPieceType(board.Bishop)

	for i := range 4 {
		self.Pieces[48+i].SetPieceTeam(board.Black)
		self.Pieces[48+i].SetPieceType(board.Pawn)
	}

	self.Pieces[60].SetPieceTeam(board.White)
	self.Pieces[60].SetPieceType(board.Bishop)

	self.Pieces[61].SetPieceTeam(board.White)
	self.Pieces[61].SetPieceType(board.King)

	self.Pieces[62].SetPieceTeam(board.White)
	self.Pieces[62].SetPieceType(board.Knight)

	self.Pieces[63].SetPieceTeam(board.White)
	self.Pieces[63].SetPieceType(board.Rook)

	for i := range 4 {
		self.Pieces[52+i].SetPieceTeam(board.White)
		self.Pieces[52+i].SetPieceType(board.Pawn)
	}

	return nil
}
