// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract Payment {
    event PaymentReceived(address indexed from, uint256 amount, string note);

    // Allow the contract to receive ETH
    receive() external payable {
        emit PaymentReceived(msg.sender, msg.value, "Direct Transfer");
    }

    // Function to pay with a note
    function pay(string memory note) external payable {
        require(msg.value > 0, "Payment amount must be greater than 0");
        emit PaymentReceived(msg.sender, msg.value, note);
    }

    // Function to withdraw funds (only owner logic simplified for demo)
    function withdraw() external {
        // In a real app, add onlyOwner modifier
        payable(msg.sender).transfer(address(this).balance);
    }
}
