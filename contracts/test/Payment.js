const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("Payment Contract", function () {
    it("Should emit PaymentReceived event on payment", async function () {
        const Payment = await ethers.getContractFactory("Payment");
        const payment = await Payment.deploy();

        const [owner, sender] = await ethers.getSigners();
        const amount = ethers.parseEther("1.0");

        await expect(payment.connect(sender).pay("Test Payment", { value: amount }))
            .to.emit(payment, "PaymentReceived")
            .withArgs(sender.address, amount, "Test Payment");

        expect(await ethers.provider.getBalance(payment.target)).to.equal(amount);
    });
});
